package data

import (
	"github.com/go-kratos/kratos/v2/log"
)

func testNopLogHelper() *log.Helper {
	return log.NewHelper(log.DefaultLogger)
}
