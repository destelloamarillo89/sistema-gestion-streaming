package fp

import (
	"github.com/samber/lo"
	"github.com/samber/mo"
)

// FilterPure filtra un slice de forma inmutable sin modificar el slice original.
func FilterPure[T any](items []T, predicate func(T) bool) []T {
	return lo.Filter(items, func(item T, _ int) bool {
		return predicate(item)
	})
}

// MapPure transforma cada elemento de un slice devolviendo un nuevo slice del tipo destino.
func MapPure[T any, R any](items []T, transform func(T) R) []R {
	return lo.Map(items, func(item T, _ int) R {
		return transform(item)
	})
}

// ReducePure pliega una colección hacia un valor acumulado mediante una función pura.
func ReducePure[T any, R any](items []T, reducer func(acc R, item T) R, initial R) R {
	return lo.Reduce(items, func(acc R, item T, _ int) R {
		return reducer(acc, item)
	}, initial)
}

// FindOption busca el primer elemento que cumpla la condición y lo envuelve en mo.Option
// para evitar punteros nil o verificaciones ambiguas de ausencia.
func FindOption[T any](items []T, predicate func(T) bool) mo.Option[T] {
	found, ok := lo.Find(items, predicate)
	if !ok {
		return mo.None[T]()
	}
	return mo.Some(found)
}

// Pipe encadena secuencialmente dos transformaciones puras (A -> B -> C).
func Pipe[A any, B any, C any](f func(A) B, g func(B) C) func(A) C {
	return func(a A) C {
		return g(f(a))
	}
}

// Ok envuelve un valor exitoso en mo.Result.
func Ok[T any](val T) mo.Result[T] {
	return mo.Ok(val)
}

// Err envuelve un error explícito en mo.Result.
func Err[T any](err error) mo.Result[T] {
	return mo.Err[T](err)
}
