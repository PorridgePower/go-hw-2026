package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ExecutorSuite struct {
	suite.Suite
	varName string
}

func (s *ExecutorSuite) SetupTest() {
	s.varName = "TEST_VAR"
}

func (s *ExecutorSuite) TearDownSubTest() {
	os.Unsetenv(s.varName)
}

func (s *ExecutorSuite) TestRunCmd() {
	s.T().Run("non existing cmd", func(t *testing.T) {
		code := RunCmd([]string{"nonexistingcmd"}, nil)
		assert.NotZero(t, code)
	})

	s.T().Run("set new var", func(t *testing.T) {
		env := Environment{s.varName: {Value: "firstvalue", NeedRemove: false}}
		code := RunCmd([]string{"testdata/test_value.sh", "firstvalue"}, env)
		assert.Zero(t, code)
	})

	s.T().Run("rewrite existing var", func(t *testing.T) {
		os.Setenv(s.varName, "firstvalue")
		env := Environment{s.varName: {Value: "secondvalue", NeedRemove: false}}
		code := RunCmd([]string{"testdata/test_value.sh", "secondvalue"}, env)
		assert.Zero(t, code)
	})

	s.T().Run("rm existing var", func(t *testing.T) {
		os.Setenv(s.varName, "firstvalue")
		env := Environment{s.varName: {Value: "", NeedRemove: true}}
		code := RunCmd([]string{"testdata/test_value.sh"}, env)
		assert.Zero(t, code)
	})
}

func TestExecutorSuite(t *testing.T) {
	suite.Run(t, new(ExecutorSuite))
}
