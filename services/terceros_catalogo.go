package services

// TercerosService expone las consultas contra el CRUD de Terceros que el
// middleware necesita al margen del motor declarativo. Hoy resuelve catálogos por
// código (ver catalogos.go); controllers/configurar.go lo usa al arranque para resolver el tipo de
// contribuyente P_NATURAL.
type TercerosService struct {
	BaseURL string
}
