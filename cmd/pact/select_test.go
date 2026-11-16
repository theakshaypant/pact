package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveForwardsSelect(t *testing.T) {
	_, selected, err := runCLIParams(t, "resolve", "--select", "build")
	require.NoError(t, err)
	assert.Equal(t, "build", selected)
}

func TestRunForwardsSelect(t *testing.T) {
	_, selected, err := runCLIParams(t, "run", "--select", "build")
	require.NoError(t, err)
	assert.Equal(t, "build", selected)
}

func TestRunSelectWithNoMatchIsAnError(t *testing.T) {
	// With a selection, a name nothing matched errors in the engine's
	// matching (see WithSelected) instead of printing "no matching
	// pipelines" and exiting 0.
	eng := &fakeEngine{matchErr: errors.New(`pipelinerun "ghost" does not match`)}
	out, _, _, err := runCLI(t, cliSnapshot(t.TempDir()), eng, "run", "--select", "ghost")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"ghost"`)
	assert.NotContains(t, out, "no matching pipelines")
}

func TestMatchHasNoSelectFlag(t *testing.T) {
	_, _, err := runCLIParams(t, "match", "--select", "x")
	require.Error(t, err, "match must not accept --select")
	assert.Contains(t, err.Error(), "unknown flag")
}

func TestExplicitlyEmptySelectIsAnError(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"explicitly empty", ""},
		{"whitespace", "  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := runCLIParams(t, "resolve", "--select", tt.value)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "--select must not be empty or whitespace")
		})
	}
}
