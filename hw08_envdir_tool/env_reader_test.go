package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadDir(t *testing.T) {
	tests := []struct {
		vars        map[string]string
		expectedEnv map[string]EnvValue
	}{
		{
			vars:        map[string]string{"FOO": "123"},
			expectedEnv: Environment{"FOO": {Value: "123", NeedRemove: false}},
		},
		{
			vars:        map[string]string{"FOO": ""},
			expectedEnv: Environment{"FOO": {Value: "", NeedRemove: true}},
		},

		{
			vars:        map[string]string{"FOO": "\n"},
			expectedEnv: Environment{"FOO": {Value: "", NeedRemove: false}},
		},
		{
			vars:        map[string]string{"FOO": "123", "FOO=BAR": "BAR"},
			expectedEnv: Environment{"FOO": {Value: "123", NeedRemove: false}},
		},
		{
			vars:        map[string]string{"BAR": "firstline\nsecondline"},
			expectedEnv: Environment{"BAR": {Value: "firstline", NeedRemove: false}},
		},
		{
			vars:        map[string]string{"BAR": "firstline\x00secondline"},
			expectedEnv: Environment{"BAR": {Value: "firstline\nsecondline", NeedRemove: false}},
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("correct case %d", i), func(t *testing.T) {
			dir := t.TempDir()
			for fname, content := range tt.vars {
				os.WriteFile(filepath.Join(dir, fname), []byte(content), 0o644)
			}
			env, _ := ReadDir(dir)
			require.EqualValues(t, env, tt.expectedEnv)
		})
	}

	t.Run("file error", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "TMP"), []byte(""), 0o222)
		env, err := ReadDir(dir)
		assert.Nil(t, env)
		assert.Error(t, err)
		assert.ErrorContains(t, err, "cannot read file")
	})
	t.Run("dir err", func(t *testing.T) {
		dir := "/tmp/notexistingdir"
		env, err := ReadDir(dir)
		assert.Nil(t, env)
		assert.Error(t, err)
		assert.ErrorContains(t, err, "cannot read dir")
	})
}
