package documentacion

import (
	"fmt"
	"strings"
)

// Documento representa un documento asociado a un caso.
type Documento struct {
	tipoDocumento  string
	entidadEmisora string
}

// ExpedienteDocumental almacena los documentos y su validacion.
type ExpedienteDocumental struct {
	codigoCaso  string
	documentos  []Documento
	observacion string
	responsable string
	estado      string
}

// expedientes almacena los expedientes documentales.
var expedientes = make(map[string]*ExpedienteDocumental)

// RegistrarDocumento registra un documento asociado al caso.
func RegistrarDocumento(codigoCaso, tipoDocumento, entidadEmisora string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	tipoDocumento = strings.TrimSpace(tipoDocumento)
	entidadEmisora = strings.TrimSpace(entidadEmisora)

	if codigoCaso == "" || tipoDocumento == "" || entidadEmisora == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	expediente, existe := expedientes[codigoCaso]

	if !existe {
		expediente = &ExpedienteDocumental{
			codigoCaso: codigoCaso,
			estado:     "PENDIENTE",
		}
		expedientes[codigoCaso] = expediente
	}

	if expediente.estado == "VALIDADA" {
		return fmt.Errorf("la documentacion ya fue validada")
	}

	nuevoDocumento := Documento{
		tipoDocumento:  tipoDocumento,
		entidadEmisora: entidadEmisora,
	}

	expediente.documentos = append(expediente.documentos, nuevoDocumento)

	return nil
}

// VerificarDocumentacion comprueba los requisitos documentales.
func VerificarDocumentacion(codigoCaso, funeraria string) (bool, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)
	funeraria = strings.TrimSpace(funeraria)

	if codigoCaso == "" || funeraria == "" {
		return false, fmt.Errorf("el codigo del caso y la funeraria son obligatorios")
	}

	expediente, existe := expedientes[codigoCaso]

	if !existe {
		return false, fmt.Errorf("no se encontro el expediente documental")
	}

	if len(expediente.documentos) == 0 {
		return false, fmt.Errorf("el expediente no contiene documentos")
	}

	return true, nil
}

// RegistrarValidacionDocumental registra el resultado de la revision.
func RegistrarValidacionDocumental(codigoCaso, observacion, responsable string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	observacion = strings.TrimSpace(observacion)
	responsable = strings.TrimSpace(responsable)

	if codigoCaso == "" || observacion == "" || responsable == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	expediente, existe := expedientes[codigoCaso]

	if !existe {
		return fmt.Errorf("no se encontro el expediente documental")
	}

	if len(expediente.documentos) == 0 {
		return fmt.Errorf("no se puede validar un expediente sin documentos")
	}

	if expediente.estado == "VALIDADA" {
		return fmt.Errorf("la documentacion ya fue validada")
	}

	expediente.observacion = observacion
	expediente.responsable = responsable
	expediente.estado = "VALIDADA"

	return nil
}

// ConsultarEstadoDocumental permite consultar el estado del expediente.
func ConsultarEstadoDocumental(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	expediente, existe := expedientes[codigoCaso]

	if !existe {
		return "", fmt.Errorf("no se encontro el expediente documental")
	}

	return expediente.estado, nil
}
