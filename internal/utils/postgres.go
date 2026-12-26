package utils

import (
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

func IsUniqueViolation(err error) bool {
	return pq.As(err, pqerror.UniqueViolation) != nil
}
