package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodrv "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/WhereverApp2026/wherever-backend/internal/amistades"
	"github.com/WhereverApp2026/wherever-backend/internal/asistente"
	"github.com/WhereverApp2026/wherever-backend/internal/auth"
	"github.com/WhereverApp2026/wherever-backend/internal/busquedas"
	"github.com/WhereverApp2026/wherever-backend/internal/chat"
	"github.com/WhereverApp2026/wherever-backend/internal/ciudades"
	"github.com/WhereverApp2026/wherever-backend/internal/consejos"
	"github.com/WhereverApp2026/wherever-backend/internal/cupones"
	"github.com/WhereverApp2026/wherever-backend/internal/errores"
	"github.com/WhereverApp2026/wherever-backend/internal/estadisticas"
	"github.com/WhereverApp2026/wherever-backend/internal/eventos"
	"github.com/WhereverApp2026/wherever-backend/internal/favoritos"
	"github.com/WhereverApp2026/wherever-backend/internal/grafo"
	"github.com/WhereverApp2026/wherever-backend/internal/grupos"
	"github.com/WhereverApp2026/wherever-backend/internal/indexes"
	"github.com/WhereverApp2026/wherever-backend/internal/insignias"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/expediente"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/menu"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/pagos"
	"github.com/WhereverApp2026/wherever-backend/internal/planes"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/mongo"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
	"github.com/WhereverApp2026/wherever-backend/internal/privacidad"
	"github.com/WhereverApp2026/wherever-backend/internal/reacciones"
	"github.com/WhereverApp2026/wherever-backend/internal/recomendaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/reportesnegocio"
	"github.com/WhereverApp2026/wherever-backend/internal/resenas"
	"github.com/WhereverApp2026/wherever-backend/internal/reservas"
	"github.com/WhereverApp2026/wherever-backend/internal/sincronizacion"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
	"github.com/WhereverApp2026/wherever-backend/internal/vaca"
	"github.com/WhereverApp2026/wherever-backend/internal/vistas"
	"github.com/WhereverApp2026/wherever-backend/internal/votaciones"
)

// expected son los índices de las hojas A1 y J1 (incluido ix_refresh_previo) más los de
// `exportaciones` (colección nueva de nv-05), el único de `descartes_usuario` (nv-24) los de `amistades` (nv-36), la cola `grafo_pendiente` (nv-52), `busquedas_recientes` (nv-22), `consentimientos` (nv-19) `grupos` (nv-37) y la Vaca (nv-58).
var expected = map[string][]string{
	usuarios.Collection:                 {"_id_", "ux_correo", "ux_google_id", "ux_codigo_amigo", "ix_nombre_busqueda", "ix_ubicacion", "ix_eliminacion", "ux_telefono_hash", "ux_nombre_usuario"},
	ciudades.Collection:                 {"_id_", "ux_ciudad", "ix_centro"},
	privacidad.ExportsCollection:        {"_id_", "ix_exportacion_estado", "ix_usuario_exportaciones", "ttl_exportacion"},
	auth.SessionsCollection:             {"_id_", "ix_familia", "ix_refresh_previo", "ix_usuario_sesiones", "ttl_sesion", "ux_refresh_hash"},
	auth.TokensCollection:               {"_id_", "ix_usuario_tipo", "ttl_token", "ux_token_hash"},
	negocios.Collection:                 {"_id_", "ix_geo_filtros", "ix_texto", "ix_autocompletar", "ix_categoria_calif", "ux_slug", "ix_propietario", "ix_destacados", "ux_qr_checkin", "ix_negocios_sello"},
	planes.Collection:                   {"_id_", "ix_dueno_estado_fecha", "ix_estado_fecha", "ix_dueno_sync", "ix_populares", "ix_amigos_feed"},
	asistente.DescartesCollection:       {"_id_", "ttl_descarte", "ix_motivo_fecha"},
	recomendaciones.Collection:          {"_id_", "ux_usuario_negocio"},
	amistades.Collection:                {"_id_", "ux_par", "ix_de_estado", "ix_para_estado"},
	grafo.Collection:                    {"_id_", "ix_disponible_en"},
	busquedas.Collection:                {"_id_", "ux_usuario_texto", "ix_usuario_fecha", "ttl_buscado_en"},
	usuarios.ConsentsCollection:         {"_id_", "ix_usuario_fecha"},
	favoritos.Collection:                {"_id_", "ux_favorito", "ix_lista", "ix_objetivo"},
	grupos.Collection:                   {"_id_", "ux_plan", "ix_integrante_actualizado", "ux_codigo_hash"},
	votaciones.Collection:               {"_id_", "ux_parada_abierta", "ix_grupo_creada", "ix_estado_cierra"},
	chat.Collection:                     {"_id_", "ix_chat", "ux_id_cliente", "ix_chat_texto", "ix_autor", "ix_reaccion_usuario", "ix_mensajes_conversacion", "ux_id_cliente_conversacion"},
	chat.ConversationCollection:         {"_id_", "ux_conversacion_par", "ix_conversacion_participante"},
	chat.NoticeCollection:               {"_id_", "ttl_hasta", "ix_usuario"},
	sincronizacion.TombstonesCollection: {"_id_", "ix_usuario_seq", "ttl_borrado"},
	sincronizacion.ActionsCollection:    {"_id_", "ux_usuario_cliente", "ttl_accion"},
	notificaciones.Collection:           {"_id_", "ix_usuario_creada", "ttl_notificacion", "ix_notif_categoria"},
	notificaciones.DevicesCollection:    {"_id_", "ux_token_hash", "ix_usuario_uso"},
	notificaciones.GroupedCollection:    {"_id_", "ix_agrupada_usuario", "ttl_agrupada"},
	expediente.Collection:               {"_id_", "ux_documento", "ix_borrar", "ix_conservar", "ix_propietario"},
	expediente.AccesosCollection:        {"_id_", "ix_acceso_negocio", "ttl_acceso"},
	vaca.ExpensesCollection:             {"_id_", "ix_gastos_grupo", "ix_gastos_pagador", "ux_id_cliente"},
	vaca.DebtsCollection:                {"_id_", "ux_deuda_corte", "ix_deudas_grupo", "ix_mis_deudas", "ix_mis_deudas_acreedor"},
	reservas.Collection:                 {"_id_", "ux_codigo", "ix_mis_reservas", "ix_agenda_negocio", "ix_bloqueos", "ix_recordatorios"},
	reservas.BloqueosCollection:         {"_id_", "ix_bloqueo_negocio"},
	reservas.MensajesCollection:         {"_id_", "ix_mensajes_reserva", "ix_mensajes_usuario", "ttl_mensajes_reserva"},
	pagos.Collection:                    {"_id_", "ux_payment_intent", "ux_idempotency", "ix_pago_reserva", "ix_conciliacion", "ix_pago_usuario", "ix_pago_negocio", "ttl_conservar_hasta"},
	pagos.LiquidacionesCollection:       {"_id_", "ux_liquidacion", "ix_liquidacion_estado", "ttl_liquidacion_conservar"},
	errores.Collection:                  {"_id_", "ux_huella", "ix_errores_modulo", "ttl_errores"},
	cupones.Collection:                  {"_id_", "ix_cupones_cerca", "ix_cupones_negocio", "ix_vencimiento"},
	cupones.CarteraCollection:           {"_id_", "ux_cartera", "ix_cartera_filtros", "ux_codigo_canje", "ix_codigo_usado", "ix_canjes_negocio", "ix_cartera_vence"},
	cupones.MetricasCollection:          {"_id_", "ux_cupon_dia"},
	resenas.CheckinsCollection:          {"_id_", "ix_mis_checkins", "ix_checkins_negocio", "ix_por_resenar", "ux_checkin_dia", "ix_checkins_pendientes"},
	resenas.Collection:                  {"_id_", "ux_resena_checkin", "ix_resenas_utiles", "ix_resenas_estrellas", "ix_resenas_recientes", "ix_mis_resenas", "ix_resenas_texto", "ix_reportadas"},
	resenas.UtilesCollection:            {"_id_", "ux_util", "ix_util_usuario"},
	menu.Collection:                     {"_id_", "ix_menu", "ix_menu_texto"},
	reportesnegocio.Collection:          {"_id_", "ix_reportes_negocio", "ix_reportes_cola", "ux_reporte_abierto", "ix_reportes_usuario"},
	vistas.Collection:                   {"_id_", "ux_vista", "ix_recientes", "ttl_vistas"},
	estadisticas.Collection:             {"_id_", "ux_negocio_fecha"},
	estadisticas.CategoriaCollection:    {"_id_", "ux_categoria_mes"},
	postales.Collection:                 {"_id_", "ix_album", "ix_postales_plan", "ix_postales_negocio", "ux_postal_imagen"},
	eventos.Collection:                  {"_id_", "ix_eventos_cerca", "ix_eventos_fin", "ix_eventos_creador", "ix_eventos_negocio"},
	postales.RecuerdosCollection:        {"_id_", "ux_recuerdo", "ix_recuerdos_fecha"},
	postales.MomentosCollection:         {"_id_", "ix_feed", "ix_etiquetados", "ix_momentos_negocio", "ux_momento_postal"},
	consejos.Collection:                 {"_id_", "ux_consejo_dia", "ttl_consejos"},
	insignias.Collection:                {"_id_", "ux_insignia_usuario"},
	insignias.MovimientosColl:           {"_id_", "ux_movimiento"},
	reacciones.MeGustaCollection:        {"_id_", "ux_me_gusta", "ix_me_gusta_objeto", "ix_me_gusta_usuario", "ix_me_gusta_dueno"},
	reacciones.ComentariosCollection:    {"_id_", "ix_comentarios_objeto", "ix_comentarios_autor", "ix_comentarios_dueno"},
}

func freshDB(t *testing.T) *mongodrv.Database {
	t.Helper()
	db := mongoClient.DB()
	require.NoError(t, db.Drop(context.Background()))
	return db
}

func specs(t *testing.T, db *mongodrv.Database, collection string) map[string]mongodrv.IndexSpecification {
	t.Helper()
	list, err := db.Collection(collection).Indexes().ListSpecifications(context.Background())
	require.NoError(t, err)
	out := map[string]mongodrv.IndexSpecification{}
	for _, s := range list {
		out[s.Name] = s
	}
	return out
}

func TestIndexes_CreatesExactlyTheDeclaredOnes(t *testing.T) {
	db := freshDB(t)

	require.NoError(t, mongo.EnsureIndexes(context.Background(), db, indexes.All()...))

	for collection, names := range expected {
		got := specs(t, db, collection)
		gotNames := make([]string, 0, len(got))
		for name := range got {
			gotNames = append(gotNames, name)
		}
		assert.ElementsMatch(t, names, gotNames, collection)
	}
}

func TestIndexes_AreIdempotent(t *testing.T) {
	db := freshDB(t)
	ctx := context.Background()

	require.NoError(t, mongo.EnsureIndexes(ctx, db, indexes.All()...))
	require.NoError(t, mongo.EnsureIndexes(ctx, db, indexes.All()...), "correr el script dos veces no falla")

	assert.Len(t, specs(t, db, auth.SessionsCollection), len(expected[auth.SessionsCollection]))
}

func TestIndexes_UniqueTTLAndPartial(t *testing.T) {
	db := freshDB(t)
	require.NoError(t, mongo.EnsureIndexes(context.Background(), db, indexes.All()...))

	for collection, names := range map[string][]string{
		usuarios.Collection:              {"ux_correo", "ux_google_id", "ux_codigo_amigo", "ux_telefono_hash", "ux_nombre_usuario"},
		ciudades.Collection:              {"ux_ciudad"},
		auth.SessionsCollection:          {"ux_refresh_hash"},
		auth.TokensCollection:            {"ux_token_hash"},
		negocios.Collection:              {"ux_slug", "ux_qr_checkin"},
		recomendaciones.Collection:       {"ux_usuario_negocio"},
		favoritos.Collection:             {"ux_favorito"},
		grupos.Collection:                {"ux_plan", "ux_codigo_hash"},
		votaciones.Collection:            {"ux_parada_abierta"},
		chat.Collection:                  {"ux_id_cliente", "ux_id_cliente_conversacion"},
		chat.ConversationCollection:      {"ux_conversacion_par"},
		notificaciones.DevicesCollection: {"ux_token_hash"},
		vaca.ExpensesCollection:          {"ux_id_cliente"},
		vaca.DebtsCollection:             {"ux_deuda_corte"},
		reservas.Collection:              {"ux_codigo"},
		pagos.Collection:                 {"ux_payment_intent", "ux_idempotency"},
		pagos.LiquidacionesCollection:    {"ux_liquidacion"},
		errores.Collection:               {"ux_huella"},
		cupones.CarteraCollection:        {"ux_cartera", "ux_codigo_canje"},
		cupones.MetricasCollection:       {"ux_cupon_dia"},
		resenas.CheckinsCollection:       {"ux_checkin_dia"},
		resenas.Collection:               {"ux_resena_checkin"},
		resenas.UtilesCollection:         {"ux_util"},
		postales.Collection:              {"ux_postal_imagen"},
		reportesnegocio.Collection:       {"ux_reporte_abierto"},
		vistas.Collection:                {"ux_vista"},
		estadisticas.Collection:          {"ux_negocio_fecha"},
		estadisticas.CategoriaCollection: {"ux_categoria_mes"},
		postales.RecuerdosCollection:     {"ux_recuerdo"},
		postales.MomentosCollection:      {"ux_momento_postal"},
		consejos.Collection:              {"ux_consejo_dia"},
		insignias.Collection:             {"ux_insignia_usuario"},
		insignias.MovimientosColl:        {"ux_movimiento"},
		reacciones.MeGustaCollection:     {"ux_me_gusta"},
	} {
		got := specs(t, db, collection)
		for _, name := range names {
			require.NotNil(t, got[name].Unique, name)
			assert.True(t, *got[name].Unique, name)
		}
	}
	for collection, name := range map[string]string{auth.SessionsCollection: "ttl_sesion", auth.TokensCollection: "ttl_token", privacidad.ExportsCollection: "ttl_exportacion", asistente.DescartesCollection: "ttl_descarte", chat.NoticeCollection: "ttl_hasta",
		pagos.Collection: "ttl_conservar_hasta", pagos.LiquidacionesCollection: "ttl_liquidacion_conservar", consejos.Collection: "ttl_consejos", notificaciones.GroupedCollection: "ttl_agrupada"} {
		ttl := specs(t, db, collection)[name]
		require.NotNil(t, ttl.ExpireAfterSeconds, name)
		assert.Equal(t, int32(0), *ttl.ExpireAfterSeconds, name)
	}
	// errores_app (nv-64): se borra 30 días después de la última aparición.
	ttl := specs(t, db, errores.Collection)["ttl_errores"]
	require.NotNil(t, ttl.ExpireAfterSeconds)
	assert.Equal(t, int32(30*24*3600), *ttl.ExpireAfterSeconds)
}

// El expediente del negocio (nv-55): un registro por tipo, borrado parcial sobre vigentes y
// bitácora de accesos que vive 5 años.
func TestIndexes_ExpedienteNegocio(t *testing.T) {
	db := freshDB(t)
	require.NoError(t, mongo.EnsureIndexes(context.Background(), db, indexes.All()...))
	docs := specs(t, db, expediente.Collection)
	require.NotNil(t, docs["ux_documento"].Unique)
	assert.True(t, *docs["ux_documento"].Unique)
	accesos := specs(t, db, expediente.AccesosCollection)
	require.NotNil(t, accesos["ttl_acceso"].ExpireAfterSeconds)
	assert.Equal(t, int32(5*365*24*60*60), *accesos["ttl_acceso"].ExpireAfterSeconds)
	assert.NotContains(t, specs(t, db, negocios.Collection), negocios.IndiceRevisionRetirado, "nv-105: sin cola del administrador")

	col := db.Collection(expediente.Collection)
	negocio := bson.NewObjectID()
	_, err := col.InsertOne(context.Background(), bson.D{{Key: "negocio_id", Value: negocio}, {Key: "tipo", Value: "ine_frente"}, {Key: "estado", Value: "vigente"}})
	require.NoError(t, err)
	_, err = col.InsertOne(context.Background(), bson.D{{Key: "negocio_id", Value: negocio}, {Key: "tipo", Value: "ine_frente"}, {Key: "estado", Value: "vigente"}})
	assert.True(t, mongodrv.IsDuplicateKeyError(err), "un registro por negocio y tipo")
}

// El menú (nv-56): búsqueda dentro del negocio en español, sin acentos.
func TestIndexes_Menu(t *testing.T) {
	db := freshDB(t)
	require.NoError(t, mongo.EnsureIndexes(context.Background(), db, indexes.All()...))
	got := specs(t, db, menu.Collection)
	require.Contains(t, got, "ix_menu")
	require.Contains(t, got, "ix_menu_texto")
	cur, err := db.Collection(menu.Collection).Indexes().List(context.Background())
	require.NoError(t, err)
	var raw []bson.M
	require.NoError(t, cur.All(context.Background(), &raw))
	for _, idx := range raw {
		if idx["name"] == "ix_menu_texto" {
			assert.Equal(t, "spanish", idx["default_language"])
		}
	}
}

func TestIndexes_NegociosTextAndPartial(t *testing.T) {
	db := freshDB(t)
	ctx := context.Background()
	require.NoError(t, mongo.EnsureIndexes(ctx, db, indexes.All()...))

	cur, err := db.Collection(negocios.Collection).Indexes().List(ctx)
	require.NoError(t, err)
	var docs []bson.M
	require.NoError(t, cur.All(ctx, &docs))
	byName := make(map[string]bson.M, len(docs))
	for _, doc := range docs {
		name, ok := doc["name"].(string)
		require.True(t, ok)
		byName[name] = doc
	}
	text, ok := byName["ix_texto"]
	require.True(t, ok)
	assert.NotNil(t, text["weights"])
	assert.Equal(t, "spanish", text["default_language"])
	partial, ok := byName["ix_destacados"]
	require.True(t, ok)
	assert.NotNil(t, partial["partialFilterExpression"])
}

// ux_google_id y ux_telefono_hash son parciales: muchas cuentas sin el campo no chocan, dos
// con el mismo valor sí. ux_codigo_amigo no es parcial: toda cuenta trae su código.
func TestIndexes_PartialGoogleIDAllowsManyWithout(t *testing.T) {
	db := freshDB(t)
	ctx := context.Background()
	require.NoError(t, mongo.EnsureIndexes(ctx, db, indexes.All()...))
	col := db.Collection(usuarios.Collection)

	_, err := col.InsertMany(ctx, []any{bson.D{{Key: "correo", Value: "a@x.test"}, {Key: "codigo_amigo", Value: "AAAA2222"}}, bson.D{{Key: "correo", Value: "b@x.test"}, {Key: "codigo_amigo", Value: "BBBB2222"}}})
	require.NoError(t, err)
	_, err = col.InsertOne(ctx, bson.D{{Key: "correo", Value: "c@x.test"}, {Key: "codigo_amigo", Value: "CCCC2222"}, {Key: "google_id", Value: "g-1"}})
	require.NoError(t, err)
	_, err = col.InsertOne(ctx, bson.D{{Key: "correo", Value: "d@x.test"}, {Key: "codigo_amigo", Value: "DDDD2222"}, {Key: "google_id", Value: "g-1"}})
	assert.True(t, mongodrv.IsDuplicateKeyError(err))
	_, err = col.InsertOne(ctx, bson.D{{Key: "correo", Value: "a@x.test"}, {Key: "codigo_amigo", Value: "EEEE2222"}})
	assert.True(t, mongodrv.IsDuplicateKeyError(err), "ux_correo")
}
