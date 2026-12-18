package duckdns

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolver_Name(t *testing.T) {
	solver := NewSolver(nil)
	assert.Equal(t, "duckdns", solver.Name())
}

func TestCheckDuckDNSAnswer(t *testing.T) {
	assert.NoError(t, checkDuckDNSAnswer("OK\tabc\tUPDATED", "_acme-challenge.x.duckdns.org."))
	assert.NoError(t, checkDuckDNSAnswer("OK", "_acme-challenge.x.duckdns.org."))
	assert.Error(t, checkDuckDNSAnswer("KO", "_acme-challenge.x.duckdns.org."))
	assert.Error(t, checkDuckDNSAnswer("", "_acme-challenge.x.duckdns.org."))
}
