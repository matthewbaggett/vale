//go:build !vale_noexpr

package check

import (
	"fmt"

	"github.com/expr-lang/expr"
)

// runFilter evaluates a compiled `--filter` expression over the rules.
func runFilter(code string, env FilterEnv) ([]any, error) {
	program, err := expr.Compile(code, expr.Env(env))
	if err != nil {
		return nil, err
	}
	output, err := expr.Run(program, env)
	if err != nil {
		return nil, err
	}
	rows, isSlice := output.([]any)
	if !isSlice {
		return nil, fmt.Errorf("filter must return a list, got %T", output)
	}
	return rows, nil
}
