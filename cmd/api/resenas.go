package main

import (
	"log/slog"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/WhereverApp2026/wherever-backend/internal/consejos"
	"github.com/WhereverApp2026/wherever-backend/internal/cupones"
	"github.com/WhereverApp2026/wherever-backend/internal/eventos"
	"github.com/WhereverApp2026/wherever-backend/internal/ia"
	"github.com/WhereverApp2026/wherever-backend/internal/imagenes"
	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/panel"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
	"github.com/WhereverApp2026/wherever-backend/internal/privacidad"
	"github.com/WhereverApp2026/wherever-backend/internal/reacciones"
	"github.com/WhereverApp2026/wherever-backend/internal/reportesnegocio"
	"github.com/WhereverApp2026/wherever-backend/internal/resenas"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/pagination"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios/account"
)

// buildResenas arma check-ins y reseñas (nv-62) y registra su ARCO y su destino en la cola de
// nv-43. Hasta que buildAsistente conecte la guardia no hay moderador de texto: todo comentario
// queda en revisión (fail-closed). Sin IMAGENES_* una reseña con fotos responde 503. Sin
// variables nuevas.
func buildResenas(db *mongodriver.Database, places *negocios.Repository, fichas *negocios.Service, users *usuarios.Repository,
	cursor *pagination.Signer, images *imagenes.Service, mods *moderacion.Service, registry *privacidad.Registry, log *slog.Logger) *resenas.Service {
	repo := resenas.NewRepository(db)
	svc := resenas.NewService(repo, places, fichas, users, cursor, log).WithModeracion(moderacion.New(nil, nil, mods, log), mods)
	if images != nil {
		svc.WithFotos(images)
	}
	mods.WithDestino(resenas.TipoColaResena, svc.Destino())
	mods.WithDestino(resenas.TipoColaRespuesta, svc.Destino())
	privacy := resenas.NewPrivacy(repo)
	registry.RegisterPurger(privacy)
	registry.RegisterExporter(privacy)
	registry.RegisterExporter(resenas.NewCheckinsPrivacy(repo))
	return svc
}

// iaClientes son los módulos que usan la guardia de IA además del asistente.
type iaClientes struct {
	cupones    *cupones.Service
	resenas    *resenas.Service
	postales   *postales.Service
	reacciones *reacciones.Service
	moderacion *moderacion.Service
	consejos   *consejos.Service
	consejoDia int
	panel      *panel.Service
	eventos    *eventos.Service
	reportes   *reportesnegocio.Service
	perfil     *account.Service
}

// conectar da la guardia a los títulos de cupones (nv-61) y a las reseñas (nv-62): respuesta
// sugerida y moderación del texto con los umbrales de `moderacion_reglas`; y a los textos de
// postales y momentos (nv-63) y de los comentarios (nv-83); al consejo del día con su cupo
// (IA_CONSEJO_DIA) y a la descripción del negocio (nv-75). nv-101 suma el texto de eventos,
// de los reportes de negocios y de la descripción del perfil: cada uno gasta una llamada de la
// guardia (IA_LIMITE_*). Sin guardia siguen como antes: sin modelo, el texto queda en revisión.
//
// nv-106: la moderación de texto pide temperatura 0 y guarda los puntajes en `cache` (7 días),
// así el mismo texto da el mismo veredicto.
func (c iaClientes) conectar(guardia *ia.Guardia, cache ia.Cache, log *slog.Logger) {
	texto := func() moderacion.TextoModerador { return moderacion.NewTextoIA(guardia).WithCache(cache) }
	c.consejos.WithIA(guardia, c.consejoDia)
	c.panel.WithIA(guardia)
	c.cupones.WithIA(guardia)
	c.resenas.WithIA(guardia).WithModeracion(moderacion.New(nil, texto(), c.moderacion, log), c.moderacion)
	c.postales.WithModeracion(moderacion.New(nil, texto(), c.moderacion, log), c.moderacion)
	c.reacciones.WithModeracion(moderacion.New(nil, texto(), c.moderacion, log), c.moderacion)
	c.eventos.WithModeracion(moderacion.New(nil, texto(), c.moderacion, log), c.moderacion)
	c.reportes.WithModeracion(moderacion.New(nil, texto(), c.moderacion, log))
	c.perfil.WithModeracion(moderacion.New(nil, texto(), c.moderacion, log))
}
