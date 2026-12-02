// Package authtest arma los módulos de identidad reales (auth, usuarios, ciudades y el trabajo
// nocturno de privacidad) contra MongoDB y Redis reales para las suites Integration, Security
// y Contract. Solo se simula el correo (buzón en memoria). Va aparte de testutil para no
// crear un ciclo con los tests internos de auth.
package authtest

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/amistades"
	"github.com/WhereverApp2026/wherever-backend/internal/asistente"
	"github.com/WhereverApp2026/wherever-backend/internal/auth"
	"github.com/WhereverApp2026/wherever-backend/internal/busquedas"
	"github.com/WhereverApp2026/wherever-backend/internal/chat"
	"github.com/WhereverApp2026/wherever-backend/internal/ciudades"
	"github.com/WhereverApp2026/wherever-backend/internal/clima"
	"github.com/WhereverApp2026/wherever-backend/internal/configuracion"
	"github.com/WhereverApp2026/wherever-backend/internal/consejos"
	"github.com/WhereverApp2026/wherever-backend/internal/contadores"
	"github.com/WhereverApp2026/wherever-backend/internal/cupones"
	"github.com/WhereverApp2026/wherever-backend/internal/errores"
	"github.com/WhereverApp2026/wherever-backend/internal/estadisticas"
	"github.com/WhereverApp2026/wherever-backend/internal/eventos"
	"github.com/WhereverApp2026/wherever-backend/internal/favoritos"
	"github.com/WhereverApp2026/wherever-backend/internal/grafo"
	"github.com/WhereverApp2026/wherever-backend/internal/grupos"
	httpapi "github.com/WhereverApp2026/wherever-backend/internal/http"
	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/ia"
	"github.com/WhereverApp2026/wherever-backend/internal/imagenes"
	"github.com/WhereverApp2026/wherever-backend/internal/indexes"
	"github.com/WhereverApp2026/wherever-backend/internal/inicio"
	"github.com/WhereverApp2026/wherever-backend/internal/insignias"
	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/alta"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/expediente"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/menu"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/panel"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/pagos"
	"github.com/WhereverApp2026/wherever-backend/internal/personas"
	"github.com/WhereverApp2026/wherever-backend/internal/planes"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/cache"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/cifrado"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/config"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/mailer"
	platformmongo "github.com/WhereverApp2026/wherever-backend/internal/platform/mongo"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
	"github.com/WhereverApp2026/wherever-backend/internal/privacidad"
	"github.com/WhereverApp2026/wherever-backend/internal/reacciones"
	"github.com/WhereverApp2026/wherever-backend/internal/recomendaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/recomendador"
	"github.com/WhereverApp2026/wherever-backend/internal/reportesnegocio"
	"github.com/WhereverApp2026/wherever-backend/internal/resenas"
	"github.com/WhereverApp2026/wherever-backend/internal/rutas"
	"github.com/WhereverApp2026/wherever-backend/internal/reservas"
	"github.com/WhereverApp2026/wherever-backend/internal/semantica"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/pagination"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/validation"
	"github.com/WhereverApp2026/wherever-backend/internal/sincronizacion"
	"github.com/WhereverApp2026/wherever-backend/internal/sugerencias"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/climatest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/googletest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/iatest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/imagenestest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/negociostest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/resenastest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/rutastest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/stripetest"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios/account"
	"github.com/WhereverApp2026/wherever-backend/internal/vaca"
	"github.com/WhereverApp2026/wherever-backend/internal/vistas"
	"github.com/WhereverApp2026/wherever-backend/internal/votaciones"
)

// Password es la contraseña de los usuarios de prueba; no es secreto de ningún entorno.
const Password = "Prueba_1234"

// Env es el módulo auth listo para probar, con su buzón y sus logs capturados.
type Env struct {
	Cfg               config.Config
	Mongo             *platformmongo.Client
	Redis             *goredis.Client
	Users             *usuarios.Repository
	Service           *auth.Service
	Account           *account.Service
	Cities            *ciudades.Service
	Negocios          *negocios.Service
	Alta              *alta.Service          // alta por pasos y revisión (nv-55)
	Expediente        *expediente.Service    // expediente cifrado (nv-55)
	Almacen           *negociostest.Almacen  // doble del bucket privado (S3)
	ImagenesNegocio   *negociostest.Imagenes // doble de las fotos del alta (nv-55); el módulo real es Imagenes (nv-45)
	Panel             *panel.Service         // panel del negocio (nv-56); las pruebas registran fuentes y observadores
	Menu              *menu.Service          // menú del negocio (nv-56), con las fotos de ImagenesNegocio
	PanelTarea        *panel.Tarea           // pausas vencidas y avisos pendientes (nv-56)
	Estadisticas      *estadisticas.Service  // estadísticas y reporte del negocio (nv-74); las vistas cuentan aquí
	Reservas          *reservas.Service      // reservas (nv-59) con candado e idempotencia en Redis reales
	Pagos             *pagos.Service         // pagos (nv-60) contra el doble de Stripe
	Stripe            *stripetest.Server     // doble de la API de Stripe (única interfaz externa simulada)
	Cupones           *cupones.Service       // cupones (nv-61) con la guardia de IA real sobre el doble
	Resenas           *resenas.Service       // check-ins y reseñas (nv-62) con la cola real de nv-43
	ModeradorResenas  *resenastest.Moderador // doble del moderador de texto de nv-42
	Postales          *postales.Service      // postales, recuerdos y momentos (nv-63) con las imágenes de Imagenes
	ModeradorPostales *resenastest.Moderador // doble del moderador de texto de nv-42 para postales y momentos
	Reacciones        *reacciones.Service    // me gusta y comentarios (nv-83) con la cola real de nv-43
	ModeradorSocial   *resenastest.Moderador // doble del moderador de texto de nv-42 para comentarios
	Avisos            *notificaciones.Agrupador
	ModeradorReportes *resenastest.Moderador // doble del moderador del detalle de reportes de negocio (nv-67)
	Eventos           *eventos.Service       // eventos, ferias y tianguis (nv-65)
	Consejos          *consejos.Service      // consejo del día (nv-75) con la guardia real sobre el doble
	ModeradorEventos  *resenastest.Moderador // doble del moderador de texto para eventos
	Planes            *planes.Service
	Votaciones        *votaciones.Service
	Chat              *chat.Service
	// Directos y ModeradorDirectos son los mensajes directos (nv-87) y su moderador de reglas.
	Directos          *chat.DirectService
	ModeradorDirectos *resenastest.Moderador
	Moderacion        *moderacion.Service // cola y reglas (nv-43)
	Insignias         *insignias.Service  // insignias de las personas (nv-78)
	Contadores        *contadores.Service // contadores del perfil con caché en Redis (nv-81)
	Recomendaciones   *recomendaciones.Service
	Clima             *clima.Servicio     // contra OpenMeteo, el doble de Open-Meteo (nv-25)
	OpenMeteo         *climatest.Servidor // la prueba cambia su respuesta, demora o falla
	Rutas             *rutas.Servicio     // contra ORS, el doble de OpenRouteService (nv-102)
	ORS               *rutastest.Servidor // la prueba cambia su estado o su demora
	Exports           *privacidad.Exports
	Grafo             *grafo.Queue // cola de nv-52; las pruebas la aplican con grafo.Worker
	Job               *privacidad.Job
	IA                *iatest.Modelo           // doble del proveedor de IA (nv-31)
	Guardia           *ia.Guardia              // la guardia real sobre el doble (nv-101 la da a los moderadores)
	Vectores          *iatest.ServidorVectores // servidor local de embeddings (nv-51)
	Semantica         *semantica.Service
	Busquedas         *busquedas.Service
	Sugerencias       *sugerencias.Service // sin grafo (degradado); las pruebas conectan Neo4j con WithGraph
	Personas          *personas.Service    // igual: perfil sin grafo hasta WithGraph (nv-70)
	Imagenes          imagenestest.Modulo  // doble del bucket y Rekognition local (nv-45)
	Google            *googletest.Emisor   // doble de Google: firma id_token y sirve sus llaves (nv-72)
	Mail              *mailer.Memory
	Log               *slog.Logger
	Logs              *testutil.LogBuffer
	modules           []httpapi.Module
}

// New deja la base y Redis vacíos, crea los índices (como scripts/indexes) y arma el módulo.
func New(t *testing.T, client *platformmongo.Client, rdb *goredis.Client, cfg config.Config) *Env {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, client.DB().Drop(ctx))
	require.NoError(t, rdb.FlushDB(ctx).Err())
	require.NoError(t, platformmongo.EnsureIndexes(ctx, client.DB(), indexes.All()...))
	return Build(t, client, rdb, cfg)
}

// MailFactory arma los dos mailers (peticiones y trabajo nocturno) con el logger del Env,
// para probar el correo real contra Mailpit (nv-06). Sin factory se usa el buzón en memoria.
type MailFactory func(log *slog.Logger) (requests, sync mailer.Mailer)

// NewWithMail es New con mailers propios.
func NewWithMail(t *testing.T, client *platformmongo.Client, rdb *goredis.Client, cfg config.Config, mail MailFactory) *Env {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, client.DB().Drop(ctx))
	require.NoError(t, rdb.FlushDB(ctx).Err())
	require.NoError(t, platformmongo.EnsureIndexes(ctx, client.DB(), indexes.All()...))
	return build(t, client, rdb, cfg, mail)
}

// Build arma el módulo sin limpiar nada (para una segunda instancia o un Redis caído).
func Build(t testing.TB, client *platformmongo.Client, rdb *goredis.Client, cfg config.Config) *Env {
	t.Helper()
	return build(t, client, rdb, cfg, nil)
}

func build(t testing.TB, client *platformmongo.Client, rdb *goredis.Client, cfg config.Config, factory MailFactory) *Env {
	t.Helper()
	log, logs := testutil.Logger()
	mail := mailer.NewMemory()
	var requests, sync mailer.Mailer = mail, mail
	if factory != nil {
		requests, sync = factory(log)
	}
	users := usuarios.NewRepository(client.DB()).WithCipher(testCipher(t, cfg.DataKeys))
	svc, err := auth.NewService(users, auth.NewRepository(client.DB()), rdb, requests, auth.Config{
		JWT:        middleware.JWTConfig{Key: cfg.JWTKey, Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience},
		AccessTTL:  cfg.AccessTTL,
		RefreshTTL: cfg.RefreshTTL,
	}, log)
	require.NoError(t, err)
	svc.WithSyncMailer(sync)
	google := googletest.Nuevo(t)
	verifier, err := auth.NewGoogleVerifier(context.Background(), googletest.ClientID, google.Cliente())
	require.NoError(t, err)
	svc.WithGoogle(verifier)
	v, err := validation.New()
	require.NoError(t, err)

	authRepo := auth.NewRepository(client.DB())
	cities := ciudades.NewService(ciudades.NewRepository(client.DB()))
	businessRepo := negocios.NewRepository(client.DB())
	cursor, err := pagination.NewSigner(cfg.CursorHMACKey)
	require.NoError(t, err)
	businesses := negocios.NewService(businessRepo, users, log).WithCursor(cursor).WithCache(cache.New(rdb, log))
	modelo := iatest.Nuevo()
	iaUses := ia.NewRegistroMongo(client.DB())
	// El doble va detrás de la guardia real (tope, caché y límites contra Redis y usos_ia).
	guardia, err := ia.NewGuardia(modelo, ia.NewContadorRedis(rdb), iaUses, ia.NewCacheRedis(rdb), guardiaConfig(cfg.IA, rdb), log)
	require.NoError(t, err)
	pesos, err := recomendador.PesosPorDefecto()
	require.NoError(t, err)
	assistant, err := asistente.NewService(guardia, businessRepo, users, asistente.NewDescartes(client.DB()),
		asistente.Config{Pesos: pesos, PlazoIA: PlazoIA}, log)
	require.NoError(t, err)
	vectores := iatest.NuevoServidorVectores(t)
	sem := semanticaDe(t, client, rdb, vectores.URL, pesos, log)
	assistant.WithSemantica(sem)
	recoRepo := recomendaciones.NewRepository(client.DB())
	searchRepo := busquedas.NewRepository(client.DB())
	searches := busquedas.NewService(searchRepo, log)
	friendRepo := amistades.NewRepository(client.DB())
	exports := privacidad.NewExports(client.DB())
	planRepo := planes.NewRepository(client.DB())
	planPrivacy := planes.NewPrivacy(planRepo)
	graph := grafo.NewQueue(client.DB(), log)
	groupRepo := grupos.NewRepository(client.DB())
	favRepo := favoritos.NewRepository(client.DB())
	syncRepo := sincronizacion.NewRepository(client.DB())
	syncActions := sincronizacion.NewActions(client.DB())
	voteRepo := votaciones.NewRepository(client.DB())
	chatRepo := chat.NewRepository(client.DB())
	modRepo := moderacion.NewRepository(client.DB())
	notifRepo := notificaciones.NewRepository(client.DB())
	notifier := notificaciones.NewService(notifRepo, cursor, log).WithUsers(users).WithPush(notificaciones.PusherFromConfig(cfg.FCM, users, notifRepo, log))
	plans := planes.NewService(planRepo, planes.NewCalculadora(businessRepo, planes.DefaultVelocidades())).WithGraph(graph).WithCursor(cursor).WithMembers(groupRepo).WithSurprises(groupRepo).WithSync(syncRepo).WithExtras(businessRepo, friendRepo, reservas.NewRepository(client.DB())).WithSharing(users).
		WithFriendsFeed(friendRepo, users, groupRepo, reacciones.NewRepository(client.DB()))
	consentRepo := usuarios.NewConsentRepository(client.DB())
	mods := moderacion.NewService(modRepo, cursor, log)
	images := imagenestest.Build(t, client.DB(), mods, log)
	registry := privacidad.NewRegistry()
	for _, p := range []privacidad.Purger{images.Privacy, auth.NewPrivacy(authRepo), exports, iaUses, planPrivacy, recomendaciones.NewPrivacy(recoRepo), busquedas.NewPrivacy(searchRepo), amistades.NewPrivacy(friendRepo), chat.NewPrivacy(chatRepo, groupRepo), grupos.NewPrivacy(groupRepo), votaciones.NewPrivacy(voteRepo), notificaciones.NewPrivacy(notifRepo), sincronizacion.NewPrivacy(syncRepo, syncActions), grafo.NewPrivacy(graph), usuarios.NewConsentPrivacy(consentRepo), moderacion.NewPrivacy(modRepo), favoritos.NewPrivacy(favRepo)} {
		registry.RegisterPurger(p)
	}
	// El documento del usuario se borra al final y solo si todo lo demás salió bien (nv-104).
	registry.RegisterLast(account.NewPrivacy(users))
	registry.RegisterExporter(account.NewPrivacy(users))
	registry.RegisterExporter(auth.NewPrivacy(authRepo))
	registry.RegisterExporter(planPrivacy)
	registry.RegisterExporter(iaUses)
	registry.RegisterExporter(recomendaciones.NewPrivacy(recoRepo))
	registry.RegisterExporter(busquedas.NewPrivacy(searchRepo))
	registry.RegisterExporter(amistades.NewPrivacy(friendRepo))
	registry.RegisterExporter(grupos.NewPrivacy(groupRepo))
	vacaRepo := vaca.NewRepository(client.DB())
	registry.RegisterExporter(vaca.NewExpensesPrivacy(vacaRepo))
	registry.RegisterExporter(vaca.NewDebtsPrivacy(vacaRepo))
	registry.RegisterExporter(favoritos.NewPrivacy(favRepo))
	registry.RegisterExporter(votaciones.NewPrivacy(voteRepo))
	registry.RegisterExporter(chat.NewPrivacy(chatRepo, groupRepo))
	// Mensajes directos (nv-87): ARCO de `conversaciones` y sus mensajes.
	convRepo := chat.NewConversationRepository(client.DB())
	registry.RegisterPurger(chat.NewDirectPrivacy(chatRepo, convRepo))
	registry.RegisterExporter(chat.NewDirectPrivacy(chatRepo, convRepo))
	registry.RegisterExporter(notificaciones.NewPrivacy(notifRepo))
	registry.RegisterExporter(usuarios.NewConsentPrivacy(consentRepo))
	registry.RegisterExporter(moderacion.NewPrivacy(modRepo))
	almacen := negociostest.NuevoAlmacen()
	fotosNegocio := negociostest.NuevasImagenes()
	exp := expediente.NewService(expediente.NewRepository(client.DB()), testCipher(t, cfg.DataKeys), almacen, log)
	expPrivacy := expediente.NewPrivacy(exp)
	registry.RegisterPurger(alta.NewPrivacy(businessRepo, businesses))
	registry.RegisterPurger(expPrivacy)
	registry.RegisterExporter(expPrivacy)
	altaSvc := alta.NewService(businessRepo, exp, users, cursor, alta.Config{AvisoVersion: cfg.VersionApp.Aviso}, log).
		WithImagenes(fotosNegocio).WithFichas(businesses).WithNotifier(notifier).WithTexto(mods)
	registry.RegisterExporter(images.Privacy)
	menuRepo := menu.NewRepository(client.DB())
	menus := menu.NewService(menuRepo, businessRepo, log).WithImagenes(fotosNegocio)
	panels := panel.NewService(businessRepo, menuRepo, exp, businesses, log).WithNotifier(notifier).WithIA(guardia).WithTexto(mods)
	if images.Service != nil {
		panels.WithImagenes(images.Service)
	}
	registry.RegisterExporter(panel.NewPrivacy(businessRepo, menuRepo))
	bookingRepo := reservas.NewRepository(client.DB())
	bookings := reservas.NewService(bookingRepo, businessRepo, users, reservas.NewRedis(rdb), cursor, log).WithNotifier(notifier).WithPlanes(plans)
	bookingPrivacy := reservas.NewPrivacy(bookingRepo).WithNegocios(businessRepo)
	registry.RegisterPurger(bookingPrivacy)
	registry.RegisterExporter(bookingPrivacy)
	stripeDoble := stripetest.New(t)
	payRepo := pagos.NewRepository(client.DB())
	pays := pagos.NewService(payRepo, pagos.NewClient(stripetest.SecretKey, stripeDoble.URL), pagos.NewRedis(rdb), pagos.ReservasDe(bookingRepo, bookings),
		businessRepo, cursor, pagos.Config{WebhookSecret: stripetest.WebhookSecret, ConnectWebhookSecret: stripetest.ConnectWebhookSecret, LinkBase: cfg.Mail.LinkBase}, log)
	bookings.WithAnticipos(pays).WithRefunder(pays)
	registry.RegisterExporter(pagos.NewPrivacy(payRepo))
	registry.RegisterExporter(pagos.NewLiquidacionesPrivacy(payRepo))
	stats := estadisticas.NewService(estadisticas.NewRepository(client.DB()), businessRepo, log)
	couponRepo := cupones.NewRepository(client.DB())
	coupons := cupones.NewService(couponRepo, businessRepo, cursor, log).WithIA(guardia)
	registry.RegisterPurger(cupones.NewPrivacy(couponRepo))
	registry.RegisterExporter(cupones.NewPrivacy(couponRepo))
	reviewRepo := resenas.NewRepository(client.DB())
	// Explorar (nv-85): «De amigos», amigos que fueron y mejor cupón.
	businesses.WithExplore(friendRepo, reviewRepo, couponRepo)
	// Corazón de las tarjetas (nv-92).
	businesses.WithFavorites(favRepo)
	moderadorResenas := resenastest.NuevoModerador()
	reviews := resenas.NewService(reviewRepo, businessRepo, businesses, users, cursor, log).
		WithModeracion(moderadorResenas, mods).WithFotos(resenastest.Fotos{P: fotosNegocio}).WithIA(guardia)
	mods.WithDestino(resenas.TipoColaResena, reviews.Destino())
	mods.WithDestino(resenas.TipoColaRespuesta, reviews.Destino())
	registry.RegisterPurger(resenas.NewPrivacy(reviewRepo))
	registry.RegisterExporter(resenas.NewPrivacy(reviewRepo))
	registry.RegisterExporter(resenas.NewCheckinsPrivacy(reviewRepo))
	cardRepo := postales.NewRepository(client.DB())
	moderadorPostales := resenastest.NuevoModerador()
	cards := postales.NewService(postales.Deps{Repo: cardRepo, Amigos: friendRepo, Planes: planRepo, Grupos: groupRepo, Negocios: businessRepo,
		Autores: users, Cursor: cursor, Log: log}).WithImagenes(images.Service).WithModeracion(moderadorPostales, mods).WithNotifier(notifier).
		WithVisitas(reviewRepo)
	mods.WithDestino(imagenes.TipoCola, cards.DestinoImagen(images.Service.Destino()))
	mods.WithDestino(postales.TipoColaPostal, cards.Destino())
	mods.WithDestino(postales.TipoColaMomento, cards.Destino())
	registry.RegisterPurger(postales.NewPrivacy(cardRepo))
	registry.RegisterExporter(postales.NewPrivacy(cardRepo))
	registry.RegisterExporter(postales.NewRecuerdosPrivacy(cardRepo))
	registry.RegisterExporter(postales.NewMomentosPrivacy(cardRepo))
	// Me gusta y comentarios (nv-83) con avisos agrupados; «Útil» de reseñas también avisa.
	avisos := notificaciones.NewAgrupador(notifRepo, notifier, log)
	reviews.WithAvisos(avisos)
	moderadorSocial := resenastest.NuevoModerador()
	socialRepo := reacciones.NewRepository(client.DB())
	social := reacciones.NewService(reacciones.Deps{Repo: socialRepo, Momentos: cards, Planes: plans, Grupos: groupRepo, Amigos: friendRepo,
		Personas: users, Cursor: cursor, Log: log}).WithModeracion(moderadorSocial, mods).WithAvisos(avisos)
	mods.WithDestino(reacciones.TipoCola, social.Destino())
	registry.RegisterPurger(reacciones.NewPrivacy(socialRepo))
	registry.RegisterExporter(reacciones.NewPrivacy(socialRepo))
	reportRepo := reportesnegocio.NewRepository(client.DB())
	moderadorReportes := resenastest.NuevoModerador()
	reports := reportesnegocio.NewService(reportRepo, businessRepo, cursor, log).WithModeracion(moderadorReportes)
	registry.RegisterPurger(reportesnegocio.NewPrivacy(reportRepo, businessRepo))
	registry.RegisterExporter(reportesnegocio.NewPrivacy(reportRepo, businessRepo))
	registry.RegisterPurger(vistas.NewPrivacy(vistas.NewRepository(client.DB()), businessRepo))
	registry.RegisterExporter(vistas.NewPrivacy(vistas.NewRepository(client.DB()), businessRepo))
	eventRepo := eventos.NewRepository(client.DB())
	moderadorEventos := resenastest.NuevoModerador()
	events := eventos.NewService(eventRepo, businessRepo, cursor, imagenestest.URLPublica, log).WithModeracion(moderadorEventos, mods)
	mods.WithDestino(eventos.TipoCola, events.Destino())
	registry.RegisterPurger(eventos.NewPrivacy(eventRepo))
	registry.RegisterExporter(eventos.NewPrivacy(eventRepo))
	insigniasRepo := insignias.NewRepository(client.DB())
	badges := insignias.NewService(insigniasRepo, log)
	registry.RegisterPurger(insignias.NewPrivacy(insigniasRepo))
	registry.RegisterExporter(insignias.NewPrivacy(insigniasRepo))
	registry.RegisterPurger(insignias.NewPrivacyPuntos(insigniasRepo))
	registry.RegisterExporter(insignias.NewPrivacyPuntos(insigniasRepo))
	// testutil.Config no fija IA_CONSEJO_DIA: se usa el valor por defecto de producción.
	tips := consejos.NewService(consejos.NewRepository(client.DB()), businessRepo, log).WithIA(guardia, consejos.CupoPorOmision)
	acc, err := account.NewService(users, svc, cities, exports, registry,
		account.Config{PhoneHMACKey: cfg.PhoneHMACKey}, log)
	require.NoError(t, err)
	acc.WithConsents(consentRepo, account.Versions{Terms: cfg.VersionApp.Terminos, Notice: cfg.VersionApp.Aviso}).WithRetiroDatosNegocio(expPrivacy).WithModeracion(moderacion.New(nil, nil, mods, log)).WithConciliador(badges).
		WithBloqueoBorrado(alta.NewBloqueoBorrado(businessRepo, bookings))
	reco, err := recomendaciones.NewService(recoRepo, users, businessRepo, pesos, log)
	require.NoError(t, err)
	reco.WithFavorites(favRepo)
	openMeteo := climatest.Nuevo(t)
	weather := clima.NewServicio(clima.NewOpenMeteo(openMeteo.URL), log)
	orsDoble := rutastest.Nuevo(t)
	limiteORS := cfg.ORS.LimiteDia
	if limiteORS == 0 {
		limiteORS = 800
	}
	routes := rutas.NewServicio(rutas.NewORS(rutastest.Llave, orsDoble.URL), limiteORS, log)
	friends, err := amistades.NewService(friendRepo, users, log)
	require.NoError(t, err)
	friends.WithGraph(graph).WithNotifier(notifier).WithPhoneKey(cfg.PhoneHMACKey)
	people, err := personas.NewService(users, friendRepo, cfg.PhoneHMACKey, log)
	require.NoError(t, err)
	people.WithProfile(users, friendRepo, groupRepo, nil).WithInsignias(badges) // sin grafo (degradado); las pruebas conectan Neo4j con WithGraph
	// Contadores y pestañas del perfil (nv-81).
	counters := contadores.NewService(contadores.NewRepository(client.DB()), cache.New(rdb, log), negocios.MexicoCity())
	people.WithContadores(counters)
	friends.WithContadores(counters)
	acc.WithContadores(counters)
	plans.WithContadores(counters).WithPerfiles(people)
	reviews.WithContadores(counters).WithPerfiles(people)
	cards.WithPerfiles(people)
	suggestions, err := sugerencias.NewService(friendRepo, users, businessRepo, log)
	require.NoError(t, err)
	appErrors, err := errores.NewService(errores.NewRepository(client.DB()), cursor)
	require.NoError(t, err)

	chats := chat.NewService(chatRepo, groupRepo, planRepo, users, cursor, log).WithNotifier(notifier)
	moderadorDirectos := resenastest.NuevoModerador()
	directs := chat.NewDirectService(chat.DirectDeps{Messages: chatRepo, Conversations: convRepo, Friends: friendRepo, Users: users, Plans: plans, PlanReader: planRepo,
		Places: businessRepo, Moments: cards, Groups: groupRepo, Moderator: moderadorDirectos, Notices: avisos, Cursor: cursor, Log: log})
	votes := votaciones.NewService(voteRepo, groupRepo, planRepo, plans, businessRepo, log).WithNotifier(notifier).WithChat(chats).WithPendientes(groupRepo)
	return &Env{
		Cfg: cfg, Mongo: client, Redis: rdb, Users: users, Service: svc, Account: acc, Cities: cities, Negocios: businesses, Planes: plans, Recomendaciones: reco, Clima: weather, OpenMeteo: openMeteo, Rutas: routes, ORS: orsDoble, Exports: exports, Grafo: graph, IA: modelo, Guardia: guardia, Votaciones: votes, Moderacion: mods, Chat: chats, Directos: directs, ModeradorDirectos: moderadorDirectos,
		Alta: altaSvc, Expediente: exp, Almacen: almacen, ImagenesNegocio: fotosNegocio, Panel: panels, Menu: menus, PanelTarea: panel.NewTarea(panels), Estadisticas: stats, Reservas: bookings, Pagos: pays, Stripe: stripeDoble, Cupones: coupons, Resenas: reviews, ModeradorResenas: moderadorResenas, Postales: cards, ModeradorPostales: moderadorPostales, Reacciones: social, ModeradorSocial: moderadorSocial, Avisos: avisos, ModeradorReportes: moderadorReportes, Eventos: events, ModeradorEventos: moderadorEventos, Consejos: tips,
		Job: privacidad.NewJob(rdb, users, exports, registry, svc, log).WithTareas(expediente.NewRetencion(exp), panel.NewTarea(panels), estadisticas.NewTarea(stats), grupos.NewLocationsTask(groupRepo), chat.NewDissolvedTask(chatRepo, groupRepo), insignias.NewTarea(badges)), Mail: mail, Google: google, Log: log, Logs: logs,
		Vectores: vectores, Semantica: sem, Sugerencias: suggestions, Personas: people, Busquedas: searches, Imagenes: images, Insignias: badges, Contadores: counters,
		modules: []httpapi.Module{
			auth.NewHandler(svc, v).WithActiveGuard(usuarios.RequireActive(users)),
			insignias.NewHandler(badges, usuarios.RequireActive(users)),
			account.NewHandler(acc, v).WithActiveGuard(usuarios.RequireActive(users)),
			ciudades.NewHandler(cities, v),
			configuracion.NewHandler(configuracion.NewService(cfg.VersionApp)),
			// semantica y busquedas van antes que negocios: si no, /lugares/:id las atiende.
			semantica.NewHandler(sem, v),
			busquedas.NewHandler(searches, v).WithActiveGuard(usuarios.RequireActive(users)),
			vistas.NewHandler(vistas.NewService(vistas.NewRepository(client.DB()), businessRepo, log).WithContador(stats), v).WithActiveGuard(usuarios.RequireActive(users)),
			menu.NewHandler(menus, v).WithActiveGuard(usuarios.RequireActive(users)),      // antes que negocios
			resenas.NewHandler(reviews, v).WithActiveGuard(usuarios.RequireActive(users)), // antes que negocios
			eventos.NewHandler(events, v).WithActiveGuard(usuarios.RequireActive(users)),
			postales.NewHandler(cards, v).WithActiveGuard(usuarios.RequireActive(users)), // antes que negocios y planes
			negocios.NewHandler(businesses, v),
			reportesnegocio.NewHandler(reports, v).WithActiveGuard(usuarios.RequireActive(users)),
			alta.NewHandler(altaSvc, v).WithActiveGuard(usuarios.RequireActive(users)),
			panel.NewHandler(panels, v).WithActiveGuard(usuarios.RequireActive(users)),
			consejos.NewHandler(tips).WithActiveGuard(usuarios.RequireActive(users)),
			estadisticas.NewHandler(stats, v).WithActiveGuard(usuarios.RequireActive(users)),
			reservas.NewHandler(bookings, v).WithActiveGuard(usuarios.RequireActive(users)),
			pagos.NewHandler(pays, v).WithActiveGuard(usuarios.RequireActive(users)),
			cupones.NewHandler(coupons, v).WithActiveGuard(usuarios.RequireActive(users)),
			moderacion.NewHandler(mods, v),
			asistente.NewHandler(assistant, v).WithActiveGuard(usuarios.RequireActive(users)),
			reacciones.NewHandler(social, v).WithActiveGuard(usuarios.RequireActive(users)), // antes que grupos y planes
			chat.NewHandler(chats, v).WithActiveGuard(usuarios.RequireActive(users)),        // antes que grupos
			votaciones.NewHandler(votes, v).WithActiveGuard(usuarios.RequireActive(users)),  // antes que grupos
			// Mensajes directos (nv-87).
			chat.NewDirectHandler(directs, v).WithActiveGuard(usuarios.RequireActive(users)),
			grupos.NewHandler(grupos.NewService(groupRepo, planRepo, friendRepo, users, cursor).WithShare(businessRepo, cfg.Mail.LinkBase).WithExtras(vacaRepo, businessRepo, users).WithNotifier(notifier), v).WithActiveGuard(usuarios.RequireActive(users)), // antes que planes
			vaca.NewHandler(vaca.NewService(vacaRepo, groupRepo, users, vaca.NewRedisLocker(rdb), cursor), v).WithActiveGuard(usuarios.RequireActive(users)),
			favoritos.NewHandler(favoritos.NewService(favRepo, businessRepo, planRepo, cursor), v).WithActiveGuard(usuarios.RequireActive(users)),
			planes.NewHandler(plans, v).WithActiveGuard(usuarios.RequireActive(users)),
			recomendaciones.NewHandler(reco, v).WithActiveGuard(usuarios.RequireActive(users)),
			clima.NewHandler(weather, cities, v),
			rutas.NewHandler(routes).WithActiveGuard(usuarios.RequireActive(users)),
			inicio.NewHandler(inicio.NewService(reco, weather), v),
			notificaciones.NewHandler(notifier, v).WithActiveGuard(usuarios.RequireActive(users)),
			imagenes.NewHandler(images.Service, v).WithActiveGuard(usuarios.RequireActive(users)),
			sincronizacion.NewHandler(sincronizacion.NewService(syncRepo, planRepo, users, cursor), v).
				WithPending(sincronizacion.NewPending(syncActions, plans, acc, users, v), usuarios.RequireActive(users)),
			errores.NewHandler(appErrors, v),
			personas.NewHandler(people).WithActiveGuard(usuarios.RequireActive(users)).WithValidator(v),
			sugerencias.NewHandler(suggestions).WithActiveGuard(usuarios.RequireActive(users)), // antes que amistades
			amistades.NewHandler(friends, v).WithActiveGuard(usuarios.RequireActive(users)),
		},
	}
}

// semanticaDe arma la búsqueda por significado (nv-51) con el adaptador real de embeddings
// contra el servidor local, detrás de los límites reales en Redis.
func semanticaDe(t testing.TB, client *platformmongo.Client, rdb *goredis.Client, url string, pesos recomendador.Pesos, log *slog.Logger) *semantica.Service {
	t.Helper()
	g, err := ia.NewGeminiVectores(ia.GeminiVectoresConfig{APIKey: iatest.LlaveFalsa, ModeloID: "gemini-embedding-2", Timeout: PlazoIA, URLBase: url})
	require.NoError(t, err)
	lim, err := ia.NewVectoresLimitados(g, ia.NewLimitadorRedis(rdb), ia.LimitesVectores{PorMinuto: 80, PorDia: 800})
	require.NoError(t, err)
	repo := semantica.NewRepository(client.DB())
	sem, err := semantica.NewService(lim, semantica.NewProductoPunto(repo), repo, ia.NewCacheRedis(rdb), semantica.Config{Pesos: pesos}, log)
	require.NoError(t, err)
	return sem
}

// PlazoIA acorta el plazo del asistente (7 s en producción) para probar el respaldo sin
// esperar: un doble con Tardar mayor a esto termina en el motor de reglas.
const PlazoIA = 2 * time.Second

// guardiaConfig toma el tope y los límites de cfg; los que vienen en cero (testutil.Config no
// los fija) usan los valores por defecto de producción.
func guardiaConfig(c config.IA, rdb *goredis.Client) ia.GuardiaConfig {
	pick := func(v, def int) int {
		if v > 0 {
			return v
		}
		return def
	}
	tope := c.TopeUSDMes
	if tope <= 0 {
		tope = 5
	}
	return ia.GuardiaConfig{
		TopeUSDMes: tope,
		Precios:    ia.Precios{EntradaUSDMTok: c.PrecioEntradaUSDMTok, SalidaUSDMTok: c.PrecioSalidaUSDMTok},
		Limites:    ia.Limites{PorHora: pick(c.LimiteHora, 10), PorMinuto: pick(c.LimiteMin, 12), PorDia: pick(c.LimiteDia, 400)},
		Limitador:  ia.NewLimitadorRedis(rdb),
	}
}

// App construye la app real con el módulo auth montado.
func (e *Env) App() *fiber.App {
	return httpapi.NewApp(e.Cfg, httpapi.Deps{
		Logger:  e.Log,
		Version: "v0.0.0-test",
		Redis:   e.Redis,
		Mongo:   e.Mongo,
		Neo4j:   testutil.DownPinger{},
		Modules: e.modules,
	})
}

// CreateUser inserta un usuario activo con rol consumidor y la contraseña de prueba.
func (e *Env) CreateUser(t *testing.T, email string) usuarios.User {
	t.Helper()
	hasher, err := auth.NewHasher()
	require.NoError(t, err)
	hash, err := hasher.Hash(Password)
	require.NoError(t, err)
	birth := time.Date(1995, 5, 17, 0, 0, 0, 0, time.UTC)
	u := usuarios.User{
		Name: "Prueba", NormalizedName: "prueba", Email: email, PasswordHash: hash, BirthDate: &birth,
		Roles: []string{middleware.RoleConsumer}, Status: usuarios.StatusActive,
	}
	require.NoError(t, e.Users.Create(context.Background(), &u))
	return u
}

// CreateAdmin inserta un usuario activo con rol administrador y la contraseña de prueba.
func (e *Env) CreateAdmin(t *testing.T, email string) usuarios.User {
	t.Helper()
	hasher, err := auth.NewHasher()
	require.NoError(t, err)
	hash, err := hasher.Hash(Password)
	require.NoError(t, err)
	u := usuarios.User{
		Name: "Admin", NormalizedName: "admin", Email: email, PasswordHash: hash,
		Roles: []string{middleware.RoleAdmin}, Status: usuarios.StatusActive,
	}
	require.NoError(t, e.Users.Create(context.Background(), &u))
	return u
}

// ClearRateLimits borra los contadores `rate:*` para que las pruebas no choquen con el
// límite de login (5 por IP cada 5 min); los fallos de login no se tocan.
func (e *Env) ClearRateLimits(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	keys, err := e.Redis.Keys(ctx, "rate:*").Result()
	require.NoError(t, err)
	if len(keys) > 0 {
		require.NoError(t, e.Redis.Del(ctx, keys...).Err())
	}
}

// ExpireLinks vence todos los tokens de enlace del usuario (sin esperar al TTL de MongoDB).
func (e *Env) ExpireLinks(t *testing.T, userID bson.ObjectID) {
	t.Helper()
	_, err := e.Mongo.DB().Collection(auth.TokensCollection).UpdateMany(context.Background(),
		bson.D{{Key: "usuario_id", Value: userID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "expira_en", Value: time.Now().UTC().Add(-time.Minute)}}}})
	require.NoError(t, err)
}

// AgeLinks mueve la creación de los enlaces del usuario al pasado para saltar el reenvío de 60 s.
func (e *Env) AgeLinks(t *testing.T, userID bson.ObjectID) {
	t.Helper()
	_, err := e.Mongo.DB().Collection(auth.TokensCollection).UpdateMany(context.Background(),
		bson.D{{Key: "usuario_id", Value: userID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "creado_en", Value: time.Now().UTC().Add(-2 * time.Minute)}}}})
	require.NoError(t, err)
}

// testCipher arma el llavero de la configuración de prueba (nil si la prueba lo quitó).
func testCipher(t testing.TB, keys string) *cifrado.Llavero {
	t.Helper()
	if keys == "" {
		return nil
	}
	l, err := cifrado.CargarLlavero(keys)
	require.NoError(t, err)
	return l
}
