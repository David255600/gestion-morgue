package necroidentificacion

import (
	"fmt"
	"strings"
)

// ConsultorIngreso establece el contrato para consultar
// si un caso se encuentra registrado en el modulo ingreso.
type ConsultorIngreso interface {
	ConsultarIngreso(codigoCaso string) (string, error)
}

// identificaciones almacena los resultados de identificacion.
var identificaciones = make(map[string]string)

// RegistrarProcesoIdentificacion registra el metodo aplicado
// y el resultado documentado, previa consulta del ingreso.
func RegistrarProcesoIdentificacion(
	consultor ConsultorIngreso,
	codigoCaso, metodo, resultado string,
) error {

	codigoCaso = strings.TrimSpace(codigoCaso)
	metodo = strings.TrimSpace(metodo)
	resultado = strings.TrimSpace(resultado)

	if codigoCaso == "" || metodo == "" {
		return fmt.Errorf("el codigo del caso y el metodo son obligatorios")
	}

	if resultado != "POSITIVO" && resultado != "NEGATIVO" {
		return fmt.Errorf("el resultado debe ser POSITIVO o NEGATIVO")
	}

	_, err := consultor.ConsultarIngreso(codigoCaso)
	if err != nil {
		return fmt.Errorf("no se puede identificar un caso no registrado: %w", err)
	}

	identificaciones[codigoCaso] = metodo + " - " + resultado

	return nil
}

// ConsultarIdentificacion consulta el resultado del proceso.
func ConsultarIdentificacion(codigoCaso string) (string, error) {

	codigoCaso = strings.TrimSpace(codigoCaso)

	resultado, existe := identificaciones[codigoCaso]
	if !existe {
		return "", fmt.Errorf("no se encontro el proceso de identificacion")
	}

	return resultado, nil
}
