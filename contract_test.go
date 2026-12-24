package plugin_test

import (
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/contract"
)

func TestContract(t *testing.T) {
	contract.Run(t, contract.Options{Root: "."})
}
