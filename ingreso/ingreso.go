package ingreso

import (
	"fmt"
	"strings"
)

// procedenciasPermitidas contiene las categorias autorizadas.
var procedenciasPermitidas = []string{
	"MUERTE_VIOLENTA",
	"TRANSITO",
	"HOSPITALARIO",
}

// fasesSistema representa las seis areas del SGIM.
var fasesSistema = [6]string{
	"Ingreso",
	"Necroidentificacion",
	"Autopsias",
	"Documentacion",
	"Tanatopraxia",
	"Entrega",
}

// Ingreso representa la informacion de ingreso de un cadaver.
type Ingreso struct {
	codigoCaso               string
	referenciaIdentificacion string
	fechaIngreso             string
	procedencia              string
	estado                   string
}

// ingresos almacena los registros mediante el codigo del caso.
var ingresos = make(map[string]*Ingreso)

// validarProcedencia comprueba que la procedencia este autorizada.
func validarProcedencia(procedencia string) bool {
	for _, permitida := range procedenciasPermitidas {
		if procedencia == permitida {
			return true
		}
	}
	return false
}

// actualizarEstado permite avanzar unicamente a la siguiente etapa.
func (i *Ingreso) actualizarEstado(nuevoEstado string) error {

	transicionesPermitidas := map[string]string{
		"INGRESADO":              "EN_NECROIDENTIFICACION",
		"EN_NECROIDENTIFICACION": "EN_AUTOPSIAS",
		"EN_AUTOPSIAS":           "EN_DOCUMENTACION",
		"EN_DOCUMENTACION":       "EN_TANATOPRAXIA",
		"EN_TANATOPRAXIA":        "EN_ENTREGA",
		"EN_ENTREGA":             "ENTREGADO",
	}

	siguienteEstado, existe := transicionesPermitidas[i.estado]

	if !existe {
		return fmt.Errorf("el caso no admite nuevas transiciones")
	}

	if nuevoEstado != siguienteEstado {
		return fmt.Errorf(
			"transicion no permitida: el siguiente estado debe ser %s",
			siguienteEstado,
		)
	}

	i.estado = nuevoEstado

	return nil
}

// generarResumen construye un resumen del ingreso.
func (i *Ingreso) generarResumen() string {
	return fmt.Sprintf(
		"Codigo: %s\nReferencia: %s\nFecha: %s\nProcedencia: %s\nEstado: %s",
		i.codigoCaso,
		i.referenciaIdentificacion,
		i.fechaIngreso,
		i.procedencia,
		i.estado,
	)
}

// RegistrarIngreso registra un nuevo ingreso.
func RegistrarIngreso(
	codigoCaso,
	referenciaIdentificacion,
	fechaIngreso,
	procedencia string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	referenciaIdentificacion = strings.TrimSpace(referenciaIdentificacion)
	fechaIngreso = strings.TrimSpace(fechaIngreso)
	procedencia = strings.TrimSpace(procedencia)

	if codigoCaso == "" || referenciaIdentificacion == "" || fechaIngreso == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	if !validarProcedencia(procedencia) {
		return fmt.Errorf("procedencia no autorizada")
	}

	if _, existe := ingresos[codigoCaso]; existe {
		return fmt.Errorf("el codigo de caso ya esta registrado")
	}

	nuevoIngreso := &Ingreso{
		codigoCaso:               codigoCaso,
		referenciaIdentificacion: referenciaIdentificacion,
		fechaIngreso:             fechaIngreso,
		procedencia:              procedencia,
		estado:                   "INGRESADO",
	}

	ingresos[codigoCaso] = nuevoIngreso

	return nil
}

// ConsultarIngreso permite consultar un ingreso registrado.
func ConsultarIngreso(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	ingreso, existe := ingresos[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro el ingreso")
	}

	return ingreso.generarResumen(), nil
}

// ActualizarEstadoIngreso modifica el estado de un ingreso.
func ActualizarEstadoIngreso(codigoCaso, nuevoEstado string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	nuevoEstado = strings.TrimSpace(nuevoEstado)

	ingreso, existe := ingresos[codigoCaso]
	if !existe {
		return fmt.Errorf("no se encontro el ingreso")
	}

	return ingreso.actualizarEstado(nuevoEstado)
}

// ServicioConsulta permite consultar ingresos desde otros paquetes.
type ServicioConsulta struct{}

// ConsultarIngreso implementa el metodo requerido por la interfaz
// del paquete necroidentificacion.
func (s ServicioConsulta) ConsultarIngreso(codigoCaso string) (string, error) {
	return ConsultarIngreso(codigoCaso)
}
