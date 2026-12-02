// Command routes imprime las rutas que registra NewApp (método y ruta, una por línea).
// Lo usa scripts/check_endpoints.sh para compararlas con docs/endpoints.md.
// Construye la app en dev, el entorno con más rutas (sondas y docs), sin conectar bases.
package main

import (
	"fmt"
	"io"
	"log/slog"
	"sort"

	"github.com/WhereverApp2026/wherever-backend/internal/amistades"
	"github.com/WhereverApp2026/wherever-backend/internal/asistente"
	"github.com/WhereverApp2026/wherever-backend/internal/auth"
	"github.com/WhereverApp2026/wherever-backend/internal/busquedas"
	"github.com/WhereverApp2026/wherever-backend/internal/chat"
	"github.com/WhereverApp2026/wherever-backend/internal/ciudades"
	"github.com/WhereverApp2026/wherever-backend/internal/clima"
	"github.com/WhereverApp2026/wherever-backend/internal/configuracion"
	"github.com/WhereverApp2026/wherever-backend/internal/consejos"
	"github.com/WhereverApp2026/wherever-backend/internal/cupones"
	"github.com/WhereverApp2026/wherever-backend/internal/errores"
	"github.com/WhereverApp2026/wherever-backend/internal/estadisticas"
	"github.com/WhereverApp2026/wherever-backend/internal/eventos"
	"github.com/WhereverApp2026/wherever-backend/internal/favoritos"
	"github.com/WhereverApp2026/wherever-backend/internal/grupos"
	httpapi "github.com/WhereverApp2026/wherever-backend/internal/http"
	"github.com/WhereverApp2026/wherever-backend/internal/imagenes"
	"github.com/WhereverApp2026/wherever-backend/internal/inicio"
	"github.com/WhereverApp2026/wherever-backend/internal/insignias"
	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/alta"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/menu"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/panel"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/pagos"
	"github.com/WhereverApp2026/wherever-backend/internal/personas"
	"github.com/WhereverApp2026/wherever-backend/internal/planes"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/config"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/redis"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
	"github.com/WhereverApp2026/wherever-backend/internal/reacciones"
	"github.com/WhereverApp2026/wherever-backend/internal/recomendaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/reportesnegocio"
	"github.com/WhereverApp2026/wherever-backend/internal/resenas"
	"github.com/WhereverApp2026/wherever-backend/internal/rutas"
	"github.com/WhereverApp2026/wherever-backend/internal/reservas"
	"github.com/WhereverApp2026/wherever-backend/internal/semantica"
	"github.com/WhereverApp2026/wherever-backend/internal/sincronizacion"
	"github.com/WhereverApp2026/wherever-backend/internal/sugerencias"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios/account"
	"github.com/WhereverApp2026/wherever-backend/internal/vaca"
	"github.com/WhereverApp2026/wherever-backend/internal/vistas"
	"github.com/WhereverApp2026/wherever-backend/internal/votaciones"
)

func main() {
	cfg := config.Config{
		Env:             config.EnvDev,
		BodyLimit:       config.MaxBodyLimit,
		RequestTimeout:  config.MaxRequestTimeout,
		RateLimitGlobal: config.DefaultRateGlobal,
		RateLimitWrites: config.DefaultRateWrites,
	}
	// El cliente no se conecta hasta usarse; aquí nunca se usa.
	rdb, err := redis.New("127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	// Los módulos se registran sin service: aquí solo importan sus rutas, nunca se atienden.
	modules := []httpapi.Module{auth.NewHandler(nil, nil), account.NewHandler(nil, nil), ciudades.NewHandler(nil, nil), configuracion.NewHandler(nil), semantica.NewHandler(nil, nil), busquedas.NewHandler(nil, nil), vistas.NewHandler(nil, nil), negocios.NewHandler(nil, nil), alta.NewHandler(nil, nil), moderacion.NewHandler(nil, nil), votaciones.NewHandler(nil, nil), grupos.NewHandler(nil, nil), favoritos.NewHandler(nil, nil), planes.NewHandler(nil, nil), asistente.NewHandler(nil, nil), recomendaciones.NewHandler(nil, nil), clima.NewHandler(nil, nil, nil), rutas.NewHandler(nil), inicio.NewHandler(nil, nil), notificaciones.NewHandler(nil, nil), sincronizacion.NewHandler(nil, nil), personas.NewHandler(nil), sugerencias.NewHandler(nil), amistades.NewHandler(nil, nil), chat.NewHandler(nil, nil), chat.NewDirectHandler(nil, nil), errores.NewHandler(nil, nil), vaca.NewHandler(nil, nil), imagenes.NewHandler(nil, nil), menu.NewHandler(nil, nil), panel.NewHandler(nil, nil), estadisticas.NewHandler(nil, nil), reservas.NewHandler(nil, nil), pagos.NewHandler(nil, nil), cupones.NewHandler(nil, nil), resenas.NewHandler(nil, nil), reacciones.NewHandler(nil, nil), postales.NewHandler(nil, nil), reportesnegocio.NewHandler(nil, nil), eventos.NewHandler(nil, nil), consejos.NewHandler(nil), insignias.NewHandler(nil, nil)}
	app := httpapi.NewApp(cfg, httpapi.Deps{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Redis: rdb, Modules: modules})

	var lines []string
	for _, route := range app.GetRoutes(true) {
		if route.Method == "HEAD" {
			continue // Fiber agrega HEAD a cada GET
		}
		lines = append(lines, route.Method+" "+route.Path)
	}
	sort.Strings(lines)
	for _, line := range lines {
		fmt.Println(line)
	}
}
