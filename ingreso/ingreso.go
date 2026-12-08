package ingreso

// procedenciasPermitidas contiene las categorias de procedencia
// autorizadas para registrar el ingreso de un cadaver.
var procedenciasPermitidas = []string{
	"MUERTE_VIOLENTA",
	"TRANSITO",
	"HOSPITALARIO",
}

// fasesSistema representa las seis areas que integran el SGIM.
var fasesSistema = [6]string{
	"Ingreso",
	"Necroidentificacion",
	"Autopsias",
	"Documentacion",
	"Tanatopraxia",
	"Entrega",
}

// ingresos almacena los registros de ingreso identificados
// mediante el codigo unico de cada caso.
var ingresos = make(map[string]string)

// RegistrarIngreso registra el ingreso de un cadaver.
func RegistrarIngreso(codigoCaso, referenciaIdentificacion, fechaIngreso, procedencia string) error {

	return nil
}

// ConsultarIngreso permite consultar un ingreso.
func ConsultarIngreso(codigoCaso string) (string, error) {

	return "", nil
}

// ActualizarEstadoIngreso modifica el estado del ingreso.
func ActualizarEstadoIngreso(codigoCaso, nuevoEstado string) error {

	return nil
}
