package sharedinterfaces

import "context"

type UseCase[T any, R any] interface {
	Execute(ctx context.Context, data T) (R, error)
}
