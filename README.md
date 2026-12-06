
# Sistema de Gestión de Inventario y Bodega para la Comercialización de Equipos de Telecomunicaciones a Proveedores

## Información general

- Universidad: Universidad Internacional del Ecuador (UIDE).
- Carrera: Ingeniería en Ciberseguridad.
- Asignatura: Programación Orientada a Objetos.
- Estudiante: Cristina Anabel Churuchumbi Campues.
- Actividad: Aprendizaje Autónomo 2.
- Lenguaje de programación: Go.

## Descripción

Proyecto académico desarrollado en Go para gestionar equipos
de telecomunicaciones destinados a su comercialización
a proveedores.

En esta segunda etapa se continúa con el desarrollo del
Aprendizaje Autónomo 1, incorporando estructuras de datos,
programación orientada a objetos, encapsulación, manejo de
errores, interfaces y polimorfismo.

## Objetivo

Desarrollar un sistema modular que permita registrar equipos,
controlar inventarios, gestionar proveedores, registrar ventas,
administrar usuarios y generar reportes, aplicando los
conocimientos adquiridos durante las unidades 1, 2 y 3.

## Tecnologías

- Lenguaje de programación: Go.
- Entorno de desarrollo: Visual Studio Code.
- Arquitectura: Modular.
- Interfaz: Consola interactiva.
- Control de versiones: Git y GitHub.
- Almacenamiento: Memoria temporal.

## Estructura del proyecto

    SistemaInventarioTelecom/
    ├── productos/
    │   └── productos.go
    ├── inventario/
    │   └── inventario.go
    ├── proveedores/
    │   └── proveedores.go
    ├── ventas/
    │   └── ventas.go
    ├── reportes/
    │   └── reportes.go
    ├── usuarios/
    │   └── usuarios.go
    ├── go.mod
    ├── main.go
    └── README.md

## Módulos y funcionalidades

### 1. Gestión de productos

- Registro y consulta de equipos.
- Actualización de precios.
- Eliminación de productos.
- Validación de códigos duplicados.
- Validación de datos y precios.

### 2. Control de inventario

- Registro de entradas y salidas de mercadería.
- Consulta de existencias disponibles.
- Verificación de stock.
- Historial de movimientos con fecha y hora.
- Validación de cantidades ingresadas.

### 3. Gestión de proveedores

- Registro de proveedores mediante RUC.
- Consulta de información.
- Actualización de números telefónicos.
- Eliminación de proveedores.
- Listado de proveedores registrados.

### 4. Gestión de ventas

- Registro de ventas.
- Verificación de disponibilidad de productos.
- Cálculo automático del valor total.
- Descuento automático del inventario.
- Consulta del historial de ventas.
- Cálculo de ingresos totales.

### 5. Generación de reportes

- Reporte general de inventario.
- Reporte general de ventas.
- Alertas de stock bajo.
- Reporte de movimientos.
- Generación de reportes mediante interfaces.

### 6. Gestión de usuarios y roles

- Registro y consulta de usuarios.
- Asignación y actualización de roles.
- Listado de usuarios.
- Verificación de permisos.
- Restricción de operaciones según el rol.
- Cambio de usuario activo para demostración.

## Aplicación de los conocimientos adquiridos

### Unidad 1: Funciones y paquetes

Se utilizaron funciones para realizar las operaciones
del sistema y paquetes independientes para organizar
cada módulo.

Esta organización facilita la reutilización del código,
el mantenimiento y la integración de funcionalidades.

### Unidad 2: Estructuras de datos y objetos

#### Arrays

Se utiliza un array para almacenar los tres roles
permitidos dentro del sistema.

    var rolesPermitidos = [3]string{
        "Administrador",
        "Operador",
        "Consultor",
    }

Se eligió un array porque la cantidad de roles es fija.

#### Slices

Se utilizan slices para almacenar las ventas, movimientos
de inventario y listados de registros.

Se eligió esta estructura porque permite agregar elementos
dinámicamente y conservar el orden de los movimientos.

#### Maps

Se utilizan maps para almacenar y consultar información
mediante claves, como códigos de productos y nombres
de usuarios.

    var registro = make(map[string]*Usuario)

Esta estructura facilita la búsqueda directa de registros.

#### Structs

En Go se utilizan structs para representar las entidades
del sistema, en lugar de clases tradicionales.

Las principales entidades representan productos,
inventario, proveedores, ventas, usuarios y reportes.

Ejemplo:

    type Usuario struct {
        nombre string
        rol    string
    }

#### Constructores

Se implementaron funciones constructoras para inicializar
los objetos y validar sus datos cuando corresponde.

Ejemplos:

- NewProducto()
- NewUsuario()
- NewReporteInventario()
- NewReporteVentas()

#### Métodos y punteros

Se utilizaron métodos asociados a las estructuras para
consultar y modificar sus atributos.

Los receptores de valor permiten consultar información,
mientras que los receptores de puntero permiten modificar
directamente el objeto original.

### Unidad 3: Encapsulación, errores e interfaces

#### Encapsulación

Se utilizaron atributos no exportados, identificados
mediante nombres que comienzan con letras minúsculas.

El acceso y modificación de estos atributos se realiza
mediante métodos como Nombre(), Rol() y SetRol().

Esto permite controlar las modificaciones de los datos.

#### Manejo de errores

Se implementaron validaciones para evitar operaciones
incorrectas durante la ejecución del sistema.

- Productos duplicados.
- Campos obligatorios vacíos.
- Precios incorrectos.
- Cantidades negativas.
- Productos inexistentes.
- Stock insuficiente.
- Roles no permitidos.
- Permisos insuficientes.

Ejemplo:

    err := ventas.Registrar(codigo, cantidad)

    if err != nil {
        fmt.Println("ERROR:", err)
    }

#### Interfaces

Se implementó la interfaz Reportable para establecer
un comportamiento común en la generación de reportes.

    type Reportable interface {
        GenerarReporte() string
    }

Esta interfaz es implementada por las estructuras:

- InformeInventario.
- InformeVentas.

#### Polimorfismo

Permite generar diferentes tipos de reportes utilizando
una misma interfaz y una función común.

    func Generar(reporte Reportable) string {
        return reporte.GenerarReporte()
    }

También se utiliza un slice de interfaces para ejecutar
diferentes reportes de manera conjunta.

#### Comentarios

Se incorporaron comentarios en las funciones y métodos
para facilitar la comprensión del código, especialmente
en las validaciones y operaciones más complejas.

## Decisiones de diseño

| Elemento | Justificación |
|---|---|
| Paquetes | Organizar el sistema por módulos. |
| Arrays | Almacenar una cantidad fija de roles. |
| Slices | Gestionar registros dinámicos y ordenados. |
| Maps | Facilitar la búsqueda mediante claves. |
| Structs | Representar las entidades del sistema. |
| Constructores | Inicializar y validar los objetos. |
| Punteros | Modificar los objetos originales. |
| Encapsulación | Controlar el acceso a los atributos. |
| Manejo de errores | Evitar operaciones incorrectas. |
| Interfaces | Unificar la generación de reportes. |

## Roles y permisos

| Funcionalidad | Administrador | Operador | Consultor |
|---|---|---|---|
| Administrar usuarios | Sí | No | No |
| Registrar productos | Sí | Sí | No |
| Actualizar información | Sí | Sí | No |
| Eliminar productos | Sí | No | No |
| Registrar movimientos | Sí | Sí | No |
| Registrar ventas | Sí | Sí | No |
| Consultar información | Sí | Sí | Sí |
| Generar reportes | Sí | Sí | Sí |

## Menú principal

    ==========================================
    SISTEMA DE GESTION DE INVENTARIO Y BODEGA
    ==========================================

    1. Gestion de productos
    2. Control de inventario
    3. Gestion de proveedores
    4. Gestion de ventas
    5. Generacion de reportes
    6. Gestion de usuarios y roles
    0. Salir del sistema

## Pruebas funcionales

Para comprobar el funcionamiento del sistema se realizaron
pruebas utilizando datos de ejemplo relacionados con equipos
de telecomunicaciones.

### Resultados del inventario

| Producto | Stock inicial | Vendido | Stock final |
|---|---:|---:|---:|
| ONT Huawei EG8041V5 | 50 | 10 | 40 |
| Router Wi-Fi 6 AX3000 | 30 | 5 | 25 |
| Grandstream GWN7664LR | 15 | 2 | 13 |
| Switch TP-Link | 20 | 3 | 17 |
| Cámara Hikvision IP | 25 | 4 | 21 |
| Total | 140 | 24 | 116 |

### Resultados generales

- Productos registrados: 5.
- Proveedores registrados: 3.
- Usuarios registrados: 4.
- Ventas realizadas: 5.
- Unidades ingresadas: 140.
- Unidades vendidas: 24.
- Unidades disponibles: 116.
- Ingresos totales: $1.565,00.
- Movimientos registrados: 10.
- Productos con stock bajo: 2.

### Validación de errores

| Prueba | Resultado |
|---|---|
| Registro de productos | Correcto |
| Producto duplicado | Rechazado |
| Cantidad negativa | Rechazada |
| Venta con stock insuficiente | Rechazada |
| Registro de proveedores | Correcto |
| Descuento automático de stock | Correcto |
| Generación de reportes | Correcto |
| Interfaces y polimorfismo | Correcto |
| Registro de usuarios | Correcto |
| Restricción de permisos | Acceso denegado |

## Ejecución

Abrir una terminal en la carpeta del proyecto.

Verificar la instalación de Go:

    go version

Organizar el código:

    go fmt ./...

Comprobar que todos los paquetes compilan:

    go build ./...

Ejecutar el sistema:

    go run .

## Alcance y limitaciones

El sistema es un prototipo académico funcional que permite
gestionar las principales operaciones de una bodega de
equipos de telecomunicaciones.

Los registros se almacenan temporalmente en memoria y
se eliminan al finalizar el programa.

El control de usuarios y roles corresponde a una simulación
de permisos y no incluye autenticación mediante contraseñas.

Las ventas todavía no se vinculan directamente con el
proveedor comprador.

## Mejoras futuras

- Implementación de una base de datos.
- Desarrollo de una interfaz gráfica.
- Autenticación mediante usuarios y contraseñas.
- Vinculación de ventas con proveedores compradores.
- Gestión de órdenes de compra.
- Exportación de reportes en PDF y Excel.

## Conclusiones

1. El desarrollo del sistema me permitió aplicar los
   conocimientos adquiridos durante las unidades 1, 2 y 3,
   utilizando estructuras de datos y principios de
   programación orientada a objetos en Go.

2. Mediante la implementación de encapsulación, manejo de
   errores e interfaces, logré mejorar la organización
   del código y controlar las operaciones del sistema.

3. Las pruebas realizadas permitieron comprobar el
   funcionamiento de los diferentes módulos, obteniendo
   un sistema funcional que servirá como base para futuras
   mejoras orientadas al sector de telecomunicaciones.

## Autora

Cristina Anabel Churuchumbi Campues

Ingeniería en Ciberseguridad

Universidad Internacional del Ecuador - UIDE

2026

