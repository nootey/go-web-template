package health

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/zap"
)

const (
	checkInterval = 10 * time.Second
	checkTimeout  = 10 * time.Second
)

var errCheckRunning = errors.New("the previous check still runs")

type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

type DBChecker struct {
	db *sql.DB
}

func NewDBChecker(db *sql.DB) *DBChecker {
	return &DBChecker{db: db}
}

func (d *DBChecker) Name() string                    { return "db" }
func (d *DBChecker) Check(ctx context.Context) error { return d.db.PingContext(ctx) }

type RedisChecker struct {
	rdb *redis.Client
}

func NewRedisChecker(rdb *redis.Client) *RedisChecker {
	return &RedisChecker{rdb: rdb}
}

func (r *RedisChecker) Name() string                    { return "redis" }
func (r *RedisChecker) Check(ctx context.Context) error { return r.rdb.Ping(ctx).Err() }

type Service struct {
	checkers []Checker
	states   map[string]error
	running  map[string]chan struct{}
	mu       sync.RWMutex
	gauge    metric.Float64Gauge
	logger   *zap.Logger
}

func New(logger *zap.Logger) (*Service, error) {
	gauge, err := otel.GetMeterProvider().Meter("go-web-template").Float64Gauge(
		"health_check_up",
		metric.WithDescription("1 = healthy, 0 = unhealthy"),
	)
	if err != nil {
		return nil, err
	}
	return &Service{
		states:  make(map[string]error),
		running: make(map[string]chan struct{}),
		gauge:   gauge,
		logger:  logger,
	}, nil
}

func (s *Service) Add(c Checker) {
	s.checkers = append(s.checkers, c)
}

func (s *Service) Name() string { return "health" }

func (s *Service) Run(ctx context.Context) error {
	s.runChecks(ctx)

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runChecks(ctx)
		case <-ctx.Done():
			return nil
		}
	}
}

func (s *Service) runChecks(ctx context.Context) {
	for _, c := range s.checkers {
		err := s.check(ctx, c)

		s.mu.Lock()
		s.states[c.Name()] = err
		s.mu.Unlock()

		val := 1.0
		if err != nil {
			val = 0.0
			s.logger.Warn("health check failed", zap.String("check", c.Name()), zap.Error(err))
		}
		s.gauge.Record(ctx, val, metric.WithAttributes(attribute.String("check", c.Name())))
	}
}

// check does not trust the checker to stop on ctx: the database driver can block on a hung server.
// A check that still runs is not started again, so stuck checks cannot use up the connection pool.
func (s *Service) check(ctx context.Context, c Checker) error {
	if previous, ok := s.running[c.Name()]; ok {
		select {
		case <-previous:
		default:
			return errCheckRunning
		}
	}

	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	finished := make(chan struct{})
	result := make(chan error, 1)
	s.running[c.Name()] = finished
	go func() {
		err := c.Check(ctx)
		close(finished)
		result <- err
	}()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) Report() Report {
	s.mu.RLock()
	defer s.mu.RUnlock()

	report := Report{Status: StatusOK, Checks: make(map[string]CheckResult, len(s.states))}
	for name, err := range s.states {
		result := CheckResult{Status: StatusOK}
		if err != nil {
			result.Status = StatusError
			report.Status = StatusDegraded
		}
		report.Checks[name] = result
	}
	return report
}
