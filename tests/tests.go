package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options())
}
