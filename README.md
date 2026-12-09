# SISTEMA DE GESTIÓN INTEGRAL DE MORGUE (SGIM)

**Versión:** 6.0  
**Lenguaje de programación:** Go  
**Tipo de proyecto:** Académico  
**Asignatura:** Programación Orientada a Objetos

## 1. Descripción del proyecto

El Sistema de Gestión Integral de Morgue (SGIM) es un proyecto académico desarrollado en Go, cuyo propósito es representar de manera organizada el proceso de gestión de ingresos, identificación, autopsias, documentación, tanatopraxia y entrega de cadáveres.

El sistema utiliza una estructura modular y un mecanismo central de coordinación que establece una secuencia obligatoria de operaciones entre sus diferentes componentes.

## 2. Objetivo general

Desarrollar un sistema modular en Go que permita representar la gestión integral de una morgue, aplicando los fundamentos de programación orientada a objetos y los recursos del lenguaje requeridos en la asignatura.

## 3. Objetivos específicos

- Organizar el programa mediante módulos independientes.
- Aplicar estructuras, métodos, interfaces, arreglos, slices y mapas.
- Implementar encapsulamiento para proteger los datos de las estructuras.
- Incorporar validaciones y manejo de errores.
- Establecer un flujo secuencial entre los módulos.
- Verificar el funcionamiento mediante pruebas automatizadas.

## 4. Estructura del sistema

El proyecto está organizado en los siguientes módulos:

| Módulo | Responsabilidad |
|---|---|
| Ingreso | Registro y control inicial de los casos. |
| Necroidentificación | Registro del proceso y resultado de identificación. |
| Autopsias | Gestión y conclusión de autopsias. |
| Documentación | Registro y validación documental. |
| Tanatopraxia | Registro y conclusión de procedimientos. |
| Entrega | Gestión y registro de la entrega. |
| Flujo | Coordinación y control de la secuencia de operaciones. |

## 5. Secuencia de funcionamiento

El paquete `flujo` coordina las operaciones de los módulos mediante la siguiente secuencia:

1. Ingreso.
2. Necroidentificación.
3. Autopsias.
4. Documentación.
5. Tanatopraxia.
6. Entrega.

El avance está condicionado por las validaciones de cada etapa.

Entre las principales restricciones implementadas se encuentran:

- No se permite avanzar si la etapa anterior está pendiente.
- No se permite operar sobre casos inexistentes.
- Una identificación negativa detiene el flujo.
- Una identificación positiva permite continuar con las etapas siguientes.
- La entrega requiere que las etapas anteriores hayan sido concluidas.
- La entrega constituye el cierre del proceso.

## 6. Conceptos de Go implementados

El desarrollo incorpora los siguientes elementos:

| Concepto | Aplicación en el proyecto |
|---|---|
| Arrays | Definición de fases del sistema. |
| Slices | Administración de elementos y opciones permitidas. |
| Maps | Almacenamiento y consulta de registros en memoria. |
| Structs | Representación de los datos de los casos. |
| Métodos | Operaciones asociadas a las estructuras. |
| Interfaces | Definición de comportamientos que permiten la interacción entre componentes. |
| Encapsulamiento | Protección de campos y métodos mediante identificadores privados. |
| Manejo de errores | Validación de operaciones y comunicación de situaciones no permitidas. |
| Modularidad | Separación de responsabilidades en paquetes. |

## 7. Validaciones y manejo de errores

El sistema incorpora controles para evitar operaciones fuera de la secuencia establecida.

Las funciones de los módulos y del coordinador utilizan validaciones y retornan errores cuando una operación no cumple las condiciones requeridas.

Esto permite identificar situaciones como:

- Registro de información incompleta.
- Consulta de casos inexistentes.
- Intentos de avanzar etapas fuera de orden.
- Resultados de identificación que impiden continuar.
- Intentos de entrega sin cumplir los requisitos establecidos.

## 8. Tecnologías utilizadas

- Lenguaje Go.
- Git para el control de versiones.
- GitHub para el almacenamiento y seguimiento del código fuente.
- Visual Studio Code como entorno de desarrollo.

## 9. Instalación y ejecución

Para trabajar con el proyecto se requiere tener Go y Git instalados.

Clonar el repositorio:

```powershell
git clone https://github.com/David255600/gestion-morgue.git
```

Ingresar al directorio:

```powershell
cd gestion-morgue
```

Ejecutar el programa:

```powershell
go run .
```

Comprobar la compilación:

```powershell
go build ./...
```

Ejecutar las pruebas automatizadas:

```powershell
go test -count=1 ./...
```

## 10. Pruebas realizadas

Se ejecutaron pruebas automatizadas para verificar:

- El funcionamiento del flujo completo.
- La detención del proceso ante una identificación negativa.
- La imposibilidad de saltar etapas.
- El rechazo de operaciones sobre casos inexistentes.
- Las validaciones correspondientes a la entrega.

Los paquetes `flujo`, `ingreso` y `necroidentificacion` cuentan con pruebas automatizadas que finalizaron satisfactoriamente.

Los demás paquetes compilan correctamente, aunque no disponen de pruebas individuales.

## 11. Conclusiones

El desarrollo del SGIM permitió aplicar los principales conceptos de programación estudiados en la asignatura, mediante una solución organizada en módulos y coordinada por un flujo central.

La implementación de estructuras, métodos, interfaces, encapsulamiento y manejo de errores permitió construir una base de software organizada y verificable.

La integración de los seis módulos permitió representar un proceso secuencial en el que cada etapa depende del cumplimiento de las condiciones anteriores.

Finalmente, las pruebas automatizadas permitieron comprobar el comportamiento de las principales operaciones y restricciones del sistema.

## 12. Limitaciones y posibles mejoras

El SGIM constituye un prototipo académico. Actualmente, los registros se administran en memoria, por lo que no existe persistencia de información entre ejecuciones.

El programa principal presenta la identificación del sistema y sus módulos. La coordinación funcional está implementada mediante las funciones del paquete `flujo` y se verifica mediante pruebas automatizadas.

Como posibles mejoras futuras se consideran:

- Incorporación de una interfaz de usuario.
- Implementación de una base de datos.
- Persistencia de los registros.
- Ampliación de las pruebas individuales de cada módulo.
- Incorporación de mecanismos adicionales de seguridad y auditoría.

---

**Repositorio del proyecto:**  
https://github.com/David255600/gestion-morgue

**Versión de referencia:** `v6.0-final`