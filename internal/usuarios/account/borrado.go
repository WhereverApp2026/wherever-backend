package account

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/apperr"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
)

// ConflictoReservasFuturas es el código del 409 cuando un negocio de la persona tiene reservas
// activas por delante (nv-104, como la baja del negocio de nv-56).
const ConflictoReservasFuturas = "reservas_futuras"

// BloqueoBorrado dice si algo impide borrar la cuenta en este momento; devuelve el código del
// 409 o "" si no hay impedimento. Lo cumple alta.BloqueoBorrado (negocios con reservas futuras).
type BloqueoBorrado interface {
	BloqueaBorrado(ctx context.Context, userID bson.ObjectID, now time.Time) (string, error)
}

// WithBloqueoBorrado conecta las comprobaciones previas al borrado de la cuenta (nv-104).
func (s *Service) WithBloqueoBorrado(b BloqueoBorrado) *Service {
	s.bloqueo = b
	return s
}

// RequestDeletion exige ELIMINAR y borra la cuenta en el momento (nv-104): primero la marca con
// el borrado en curso (ya no inicia sesión ni sale en búsquedas, perfiles ni como autor), cierra
// las sesiones y corre todos los Purger. Si un módulo falla, la cuenta queda marcada y el trabajo
// nocturno lo reintenta; la respuesta es la misma. Repetirlo con un token aún vivo es seguro.
func (s *Service) RequestDeletion(ctx context.Context, claims *middleware.Claims, confirmation string) error {
	if confirmation != DeleteConfirmation {
		return apperr.Validation("datos inválidos", apperr.FieldError{Field: "confirmacion", Message: "escribe ELIMINAR para confirmar"})
	}
	userID, err := userIDOf(claims)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user, err := s.deletable(ctx, userID, now)
	if err != nil {
		return err
	}
	if user.Status == usuarios.StatusActive {
		if _, err := s.users.MarkForDeletion(ctx, userID, now); err != nil {
			return s.userError(err)
		}
	}
	if err := s.sessions.CloseAllSessions(ctx, userID); err != nil {
		return err
	}
	// Sin el contexto de la petición: si la app se desconecta, el borrado sigue.
	if err := s.registry.PurgeAccount(context.WithoutCancel(ctx), userID); err != nil {
		s.log.ErrorContext(ctx, "borrado de cuenta incompleto; lo reintenta el trabajo nocturno",
			"evento", "borrado_incompleto", "error", err.Error())
	}
	return nil
}

// deletable trae la cuenta y comprueba que se pueda borrar: activa o con el borrado en curso
// (bloqueada = 403). El primer intento se frena si un negocio tiene reservas futuras; una cuenta
// que ya está borrándose no: sus negocios ya se dieron de baja o se dan en el reintento.
func (s *Service) deletable(ctx context.Context, userID bson.ObjectID, now time.Time) (usuarios.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return usuarios.User{}, s.userError(err)
	}
	switch {
	case user.Status == usuarios.StatusPendingDeletion:
		return user, nil
	case user.Status != usuarios.StatusActive:
		return usuarios.User{}, apperr.Forbidden("la cuenta no está activa")
	case s.bloqueo == nil:
		return user, nil
	}
	code, err := s.bloqueo.BloqueaBorrado(ctx, user.ID, now)
	if err != nil {
		return usuarios.User{}, dbError(err)
	}
	if code != "" {
		return usuarios.User{}, apperr.Conflict(code)
	}
	return user, nil
}
