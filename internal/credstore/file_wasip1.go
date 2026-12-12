package credstore

import (
	"errors"
	cliamp "github.com/cliamp/provider-qobuz/sdk"
	"io/fs"
)

type File[T any] struct{ Name string }

func (f File[T]) Load() (*T, error) {
	var value *T
	err := cliamp.Call("credentials.get", map[string]string{"key": "account"}, &value)
	if err == nil && value == nil {
		err = fs.ErrNotExist
	}
	return value, err
}
func (f File[T]) Save(value *T) error {
	return cliamp.Call("credentials.set", map[string]any{"key": "account", "value": value}, nil)
}
func (f File[T]) Delete() (bool, error) {
	err := cliamp.Call("credentials.delete", map[string]string{"key": "account"}, nil)
	return err == nil, err
}
func (f File[T]) Path() (string, error) {
	return "", errors.New("the player owns the credential store")
}
