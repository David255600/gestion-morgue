package entrega

import (
	"fmt"
	"strings"
)

// Entrega representa la entrega de un cadaver.
type Entrega struct {
	codigoCaso     string
	nombreReceptor string
	parentesco     string
	fechaEntrega   string
	estado         string
}

// entregas almacena las entregas registradas.
var entregas = make(map[string]*Entrega)

// requisitosCumplidos almacena los casos habilitados para entrega.
var requisitosCumplidos = make(map[string]bool)

// VerificarRequisitosEntrega comprueba si el caso cumple los requisitos.
func VerificarRequisitosEntrega(codigoCaso string) (bool, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	if codigoCaso == "" {
		return false, fmt.Errorf("el codigo del caso es obligatorio")
	}

	if !requisitosCumplidos[codigoCaso] {
		return false, fmt.Errorf("el caso no cumple los requisitos para la entrega")
	}

	return true, nil
}

// HabilitarEntrega permite registrar que un caso cumplio las etapas anteriores.
// Esta funcion sera utilizada por el coordinador central del sistema.
func HabilitarEntrega(codigoCaso string) error {

	codigoCaso = strings.TrimSpace(codigoCaso)

	if codigoCaso == "" {
		return fmt.Errorf("el codigo del caso es obligatorio")
	}

	requisitosCumplidos[codigoCaso] = true

	return nil
}

// RegistrarEntrega registra la entrega del cadaver a un receptor autorizado.
func RegistrarEntrega(
	codigoCaso, nombreReceptor, parentesco, fechaEntrega string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	nombreReceptor = strings.TrimSpace(nombreReceptor)
	parentesco = strings.TrimSpace(parentesco)
	fechaEntrega = strings.TrimSpace(fechaEntrega)

	if codigoCaso == "" || nombreReceptor == "" ||
		parentesco == "" || fechaEntrega == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	puedeEntregarse, err := VerificarRequisitosEntrega(codigoCaso)
	if err != nil {
		return err
	}

	if !puedeEntregarse {
		return fmt.Errorf("el caso no esta habilitado para entrega")
	}

	if _, existe := entregas[codigoCaso]; existe {
		return fmt.Errorf("el caso ya tiene una entrega registrada")
	}

	nuevaEntrega := &Entrega{
		codigoCaso:     codigoCaso,
		nombreReceptor: nombreReceptor,
		parentesco:     parentesco,
		fechaEntrega:   fechaEntrega,
		estado:         "ENTREGADO",
	}

	entregas[codigoCaso] = nuevaEntrega

	return nil
}

// ConsultarEstadoEntrega permite consultar el estado de la entrega.
func ConsultarEstadoEntrega(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	entrega, existe := entregas[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro la entrega")
	}

	return entrega.estado, nil
}

// ConsultarEntrega permite consultar los datos de la entrega.
func ConsultarEntrega(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	entrega, existe := entregas[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro la entrega")
	}

	return fmt.Sprintf(
		"Caso: %s\nReceptor: %s\nParentesco: %s\nFecha: %s\nEstado: %s",
		entrega.codigoCaso,
		entrega.nombreReceptor,
		entrega.parentesco,
		entrega.fechaEntrega,
		entrega.estado,
	), nil
}
