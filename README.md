# Sistema de Gestión de Inventario y Bodega para la Comercialización de Equipos de Telecomunicaciones a Proveedores

## Información general

- Universidad: Universidad Internacional del Ecuador (UIDE).
- Carrera: Ingeniería en Ciberseguridad.
- Asignatura: Programación Orientada a Objetos.
- Estudiante: Cristina Anabel Churuchumbi Campues.
- Actividad: Proyecto Integrador Final.
- Lenguaje de programación: Go.

## Descripción

Proyecto académico desarrollado en Go para gestionar equipos de telecomunicaciones destinados a su comercialización
a proveedores.

El proyecto integra los aprendizajes autónomos 1 y 2 y amplía sus funcionalidades mediante una API REST, intercambio de datos JSON y mecanismos de concurrencia y sincronización.

## Objetivo

Desarrollar un sistema modular que permita registrar equipos,
controlar inventarios, gestionar proveedores, registrar ventas,
administrar usuarios y generar reportes, aplicando los
conocimientos adquiridos durante las unidades de la asignatura.

## Tecnologías

- Lenguaje de programación: Go.
- Entorno de desarrollo: Visual Studio Code.
- Arquitectura: Modular.
- Interfaz: Consola interactiva y API REST local.
- Bibliotecas estándar: net/http, encoding/json, sync y time.
- Herramientas de pruebas: PowerShell y navegador web.
- Control de versiones: Git y GitHub.
- Almacenamiento: Memoria temporal.

## Estructura del proyecto

    SistemaInventarioTelecom/
    ├── api/
    │   ├── inventario.go
    │   ├── proveedores.go
    │   ├── reportes.go
    │   ├── rutas.go
    │   ├── servidor.go
    │   ├── usuarios.go
    │   └── ventas.go
    ├── pruebas/
    │   ├── concurrencia.go
    │   └── inventario/
    │       └── main.go
    ├── productos/
    │   └── productos.go
    ├── inventario/
    │   └── invetario.go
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

## Arquitectura e integración REST

La consola y la API reutilizan los paquetes de negocio. El servidor HTTP recibe solicitudes, selecciona la ruta correspondiente, ejecuta las validaciones del módulo y devuelve una respuesta JSON. Los datos permanecen en memoria durante la ejecución.

```mermaid
flowchart TD
    A[Consola interactiva] --> D[Modulos de negocio]
    B[Cliente HTTP] --> C[API REST y Mutex]
    C --> D
    D --> E[Datos en memoria]
    C --> F[Respuesta JSON]
```

### Servicios web implementados

Dirección local: `http://localhost:8081`. Se implementaron 24 operaciones funcionales y dos rutas adicionales de estado (`GET /estado` y `GET /salud`).

| N.º | Módulo | Método | Ruta | Función |
|---:|---|---|---|---|
| 1 | Productos | GET | `/productos` | Listar productos |
| 2 | Productos | POST | `/productos` | Registrar producto |
| 3 | Productos | PUT | `/productos/{codigo}` | Actualizar precio |
| 4 | Productos | DELETE | `/productos/{codigo}` | Eliminar producto |
| 5 | Inventario | POST | `/inventario/entrada` | Registrar entrada |
| 6 | Inventario | POST | `/inventario/salida` | Registrar salida |
| 7 | Inventario | GET | `/inventario/stock/{codigo}` | Consultar stock |
| 8 | Inventario | GET | `/inventario/movimientos` | Consultar movimientos |
| 9 | Proveedores | POST | `/proveedores` | Registrar proveedor |
| 10 | Proveedores | GET | `/proveedores` | Listar proveedores |
| 11 | Proveedores | PUT | `/proveedores/{ruc}` | Actualizar teléfono |
| 12 | Proveedores | DELETE | `/proveedores/{ruc}` | Eliminar proveedor |
| 13 | Ventas | POST | `/ventas` | Registrar venta |
| 14 | Ventas | GET | `/ventas` | Listar ventas |
| 15 | Ventas | GET | `/ventas/{id}` | Consultar venta |
| 16 | Ventas | GET | `/ventas/ingresos` | Consultar ingresos |
| 17 | Reportes | GET | `/reportes/inventario` | Reporte de inventario |
| 18 | Reportes | GET | `/reportes/ventas` | Reporte de ventas |
| 19 | Reportes | GET | `/reportes/stock-bajo?minimo=10` | Reporte de stock bajo |
| 20 | Reportes | GET | `/reportes/movimientos` | Reporte de movimientos |
| 21 | Usuarios | POST | `/usuarios` | Registrar usuario |
| 22 | Usuarios | GET | `/usuarios` | Listar usuarios |
| 23 | Usuarios | GET | `/usuarios/roles` | Listar roles |
| 24 | Usuarios | PUT | `/usuarios/{nombre}/rol` | Actualizar rol |

Los métodos GET consultan información; POST registra datos; PUT actualiza información y DELETE elimina registros. Se emplean códigos HTTP como 200, 201, 400, 404 y 409 según el resultado de la operación.

### Serialización y deserialización JSON

Se utiliza `encoding/json` para convertir solicitudes en estructuras Go y generar respuestas. Las estructuras de intercambio, como `ProductoJSON`, permiten exponer los datos necesarios sin modificar los atributos privados de las entidades.

### Concurrencia y sincronización

El servidor HTTP atiende solicitudes concurrentes. Implementé `sync.Mutex` para serializar el acceso de las solicitudes HTTP a los datos compartidos. En los programas de prueba utilicé goroutines para enviar diez solicitudes, canales para recopilar resultados y `sync.WaitGroup` para esperar su finalización antes de cerrar el canal.

```go
var mutex sync.Mutex
handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    mutex.Lock()
    defer mutex.Unlock()
    mux.ServeHTTP(w, r)
})
```

Esta decisión prioriza la consistencia de los datos sobre el paralelismo de las operaciones de negocio. El bloqueo protege las solicitudes que pasan por el servidor, no cualquier acceso externo a los paquetes. Se configuraron tiempos de espera HTTP y una escucha local mediante `net.Listen`, verificando el puerto antes de anunciar el inicio.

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
| API REST | Reutilizar la lógica de negocio desde clientes HTTP. |
| JSON | Intercambiar datos en un formato interoperable. |
| Goroutines y canales | Ejecutar solicitudes concurrentes y recopilar resultados. |
| WaitGroup | Esperar la finalización de las goroutines. |
| Mutex | Serializar el acceso HTTP a datos compartidos. |

## Roles y permisos

La siguiente matriz corresponde al diseño de permisos del sistema de consola. La API todavía no exige autenticación ni aplica esta matriz a las solicitudes HTTP.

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
    7. Iniciar servicios web API REST
    0. Salir del sistema

## Pruebas funcionales del Aprendizaje Autónomo 2

Para comprobar el funcionamiento del sistema se realizaron
pruebas utilizando datos de ejemplo relacionados con equipos de telecomunicaciones.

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

## Pruebas del Proyecto Integrador Final

Los siguientes resultados corresponden a ejecuciones independientes de la API realizadas el 13 de diciembre de 2026; no se acumulan con los resultados históricos del Aprendizaje Autónomo 2.

| Prueba | Resultado observado |
|---|---|
| Consulta de estado concurrente | 10 respuestas HTTP 200 de 10 solicitudes |
| Tiempo total de esa prueba | 28,4437 ms |
| Inventario concurrente TEST001 | Stock observado: 50 unidades, igual al esperado |
| Reporte de inventario | 2 productos, 22 unidades |
| Reporte de ventas | 1 venta, USD 136,50 |
| Stock bajo | RTR001: 5 unidades, mínimo 10 |
| Reporte de movimientos | 2 entradas y 1 salida |
| Actualización de AP001 | Precio actualizado de USD 85 a USD 95 |
| Eliminación de AP001 | Producto ausente del listado posterior |
| Venta con stock insuficiente | Rechazada: 17 disponibles, 100 solicitadas |
| Usuarios y roles | 4 usuarios listados; cambio de Operador a Consultor |
| Rol Supervisor | Rechazado por no estar permitido |
| go vet ./... | Sin diagnósticos visibles |
| go test ./... | Paquetes procesados; sin archivos de pruebas unitarias |

Se realizaron pruebas funcionales de los seis módulos. La captura de stock coincide con el resultado esperado de diez entradas de cinco unidades; queda pendiente conservar la salida específica de la segunda prueba concurrente. Estos resultados no constituyen una demostración exhaustiva de ausencia de condiciones de carrera.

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

### Ejecución de la API REST

Después de ejecutar `go run .`, seleccionar la opción `7`. Mantener el servidor abierto y utilizar otra terminal para las solicitudes.

```powershell
Invoke-RestMethod -Uri "http://localhost:8081/estado"
Invoke-RestMethod -Uri "http://localhost:8081/productos" -Method Post -ContentType "application/json" -Body '{"codigo":"ONT001","nombre":"ONT Huawei WiFi 6","precio":45.50}'
Invoke-RestMethod -Uri "http://localhost:8081/inventario/entrada" -Method Post -ContentType "application/json" -Body '{"codigo":"ONT001","cantidad":20}'
Invoke-RestMethod -Uri "http://localhost:8081/inventario/stock/ONT001"
```

Utilizar códigos nuevos si ya existen registros. Para consultar los reportes se puede abrir `http://localhost:8081/reportes/inventario` en el navegador.

### Pruebas de concurrencia

Con el servidor activo, ejecutar:

```powershell
go run ./pruebas
```

Para la segunda prueba, registrar primero el producto TEST001 con stock inicial cero:

```powershell
Invoke-RestMethod -Uri "http://localhost:8081/productos" -Method Post -ContentType "application/json" -Body '{"codigo":"TEST001","nombre":"Equipo de prueba concurrencia","precio":25}'
go run ./pruebas/inventario
Invoke-RestMethod -Uri "http://localhost:8081/inventario/stock/TEST001"
```

Cada ejecución exitosa de la segunda prueba agrega 50 unidades. No repetirla si se desea conservar el resultado inicial.

### Verificación técnica y control de versiones

```powershell
go build ./...
go vet ./...
go test ./...
git branch
git status
```

Rama de trabajo: `proyecto-integrador-final`. El mensaje `[no test files]` indica que no existen pruebas automatizadas `_test.go`.

## Alcance y limitaciones

El sistema es un prototipo académico funcional que permite
gestionar las principales operaciones de una bodega de
equipos de telecomunicaciones.

Los registros se almacenan temporalmente en memoria y
se eliminan al finalizar el programa.

El control de usuarios y roles corresponde a una simulación
de permisos y no incluye autenticación mediante contraseñas. La API HTTP tampoco aplica autorización por roles. Se limita a la dirección local 127.0.0.1 y no debe exponerse a producción. No existen pruebas unitarias automatizadas ni una verificación exhaustiva de concurrencia.
Las ventas todavía no se vinculan directamente con el
proveedor comprador.

## Mejoras futuras

- Implementación de una base de datos.
- Desarrollo de una interfaz gráfica.
- Autenticación mediante usuarios y contraseñas y autorización efectiva en la API.
- Pruebas unitarias, de integración y detección de condiciones de carrera.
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

4. La integración de los servicios REST me permitió ampliar el sistema y comprobar el intercambio de datos JSON desde diferentes clientes, reutilizando los módulos desarrollados anteriormente.

5. Mediante las goroutines, canales y mecanismos de sincronización comprendí la importancia de controlar el acceso concurrente a los datos para mantener la consistencia del inventario.

## Referencias técnicas

- Go. Documentación de net/http: https://pkg.go.dev/net/http
- Go. Documentación de encoding/json: https://pkg.go.dev/encoding/json
- Go. Documentación de sync: https://pkg.go.dev/sync
- Go. A Tour of Go: https://go.dev/tour/

## Autora

Cristina Anabel Churuchumbi Campues

Ingeniería en Ciberseguridad

Universidad Internacional del Ecuador - UIDE

2026
