package domain

import (
	"fmt"

	"github.com/tahminator/forthepeople/internal/errs"
)

var ErrAccountLimit = fmt.Errorf("%w: you can connect up to %d accounts; remove one to add another", errs.ErrConflict, AccountLimit)
