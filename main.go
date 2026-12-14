package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"inventariotelecom/api"
	"inventariotelecom/inventario"
	"inventariotelecom/productos"
	"inventariotelecom/proveedores"
	"inventariotelecom/reportes"
	"inventariotelecom/usuarios"
	"inventariotelecom/ventas"
)

var lector = bufio.NewScanner(os.Stdin)
var usuarioActual = "Cristina"

// leerTexto permite ingresar informacion desde el teclado.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)

	if !lector.Scan() {
		fmt.Println("\nSistema finalizado.")
		os.Exit(0)
	}

	return strings.TrimSpace(lector.Text())
}

// leerEntero valida el ingreso de numeros enteros.
func leerEntero(mensaje string) int {
	for {
		texto := leerTexto(mensaje)
		numero, err := strconv.Atoi(texto)

		if err == nil {
			return numero
		}

		fmt.Println("Error: ingrese un numero entero.")
	}
}

// leerDecimal valida el ingreso de valores decimales.
func leerDecimal(mensaje string) float64 {
	for {
		texto := leerTexto(mensaje)
		texto = strings.ReplaceAll(texto, ",", ".")

		numero, err := strconv.ParseFloat(texto, 64)

		if err == nil && !math.IsNaN(numero) &&
			!math.IsInf(numero, 0) {
			return numero
		}

		fmt.Println("Error: ingrese un valor numerico.")
	}
}

// mostrarResultado presenta el resultado de una operacion.
func mostrarResultado(resultado bool, mensaje string) {
	if resultado {
		fmt.Println("EXITO:", mensaje)
	} else {
		fmt.Println("ERROR: no se pudo realizar la operacion.")
	}
}

// mostrarError presenta los errores de los modulos.
func mostrarError(err error, mensaje string) {
	if err != nil {
		fmt.Println("ERROR:", err)
	} else {
		fmt.Println("EXITO:", mensaje)
	}
}

// verificarPermiso controla las operaciones segun el rol.
func verificarPermiso(accion string) bool {
	if !usuarios.VerificarPermiso(usuarioActual, accion) {
		fmt.Println("ACCESO DENEGADO: permisos insuficientes.")
		return false
	}

	return true
}

func encabezado(titulo string) {
	fmt.Println("\n==========================================")
	fmt.Println(titulo)
	fmt.Println("==========================================")
}

// MODULO 1: GESTION DE PRODUCTOS
func menuProductos() {
	for {
		encabezado("GESTION DE PRODUCTOS")

		fmt.Println("1. Registrar producto")
		fmt.Println("2. Consultar producto")
		fmt.Println("3. Actualizar precio")
		fmt.Println("4. Eliminar producto")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			if !verificarPermiso("registrar") {
				continue
			}

			codigo := leerTexto("Codigo: ")
			nombre := leerTexto("Nombre: ")
			precio := leerDecimal("Precio unitario: $")

			mostrarResultado(
				productos.RegistrarProducto(codigo, nombre, precio),
				"Producto registrado correctamente.",
			)

		case 2:
			codigo := leerTexto("Codigo del producto: ")
			fmt.Println(productos.ConsultarProducto(codigo))

		case 3:
			if !verificarPermiso("actualizar") {
				continue
			}

			codigo := leerTexto("Codigo del producto: ")
			precio := leerDecimal("Nuevo precio: $")

			mostrarResultado(
				productos.ActualizarProducto(codigo, precio),
				"Precio actualizado correctamente.",
			)

		case 4:
			if !verificarPermiso("administrar") {
				continue
			}

			codigo := leerTexto("Codigo del producto: ")

			// Evita eliminar productos que mantienen existencias.
			if inventario.ConsultarStock(codigo) > 0 {
				fmt.Println("ERROR: el producto mantiene stock.")
				continue
			}

			mostrarResultado(
				productos.EliminarProducto(codigo),
				"Producto eliminado correctamente.",
			)

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// MODULO 2: CONTROL DE INVENTARIO
func menuInventario() {
	for {
		encabezado("CONTROL DE INVENTARIO")

		fmt.Println("1. Registrar entrada de mercaderia")
		fmt.Println("2. Registrar salida de mercaderia")
		fmt.Println("3. Consultar stock")
		fmt.Println("4. Consultar movimientos")
		fmt.Println("5. Consultar inventario general")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			if !verificarPermiso("registrar") {
				continue
			}

			codigo := leerTexto("Codigo del producto: ")

			// Comprueba que el producto exista en el catalogo.
			_, err := productos.Buscar(codigo)

			if err != nil {
				fmt.Println("ERROR:", err)
				continue
			}

			cantidad := leerEntero("Cantidad de ingreso: ")

			mostrarError(
				inventario.IngresarMercaderia(codigo, cantidad),
				"Entrada registrada correctamente.",
			)

		case 2:
			if !verificarPermiso("actualizar") {
				continue
			}

			codigo := leerTexto("Codigo del producto: ")
			cantidad := leerEntero("Cantidad de salida: ")

			mostrarError(
				inventario.RetirarMercaderia(codigo, cantidad),
				"Salida registrada correctamente.",
			)

		case 3:
			codigo := leerTexto("Codigo del producto: ")

			fmt.Println(
				"Stock disponible:",
				inventario.ConsultarStock(codigo),
			)

		case 4:
			fmt.Println(reportes.ReporteMovimientos())

		case 5:
			fmt.Println(reportes.ReporteInventario())

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// MODULO 3: GESTION DE PROVEEDORES
func menuProveedores() {
	for {
		encabezado("GESTION DE PROVEEDORES")

		fmt.Println("1. Registrar proveedor")
		fmt.Println("2. Consultar proveedor")
		fmt.Println("3. Actualizar telefono")
		fmt.Println("4. Eliminar proveedor")
		fmt.Println("5. Listar proveedores")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			if !verificarPermiso("registrar") {
				continue
			}

			ruc := leerTexto("RUC: ")
			nombre := leerTexto("Nombre de la empresa: ")
			telefono := leerTexto("Telefono: ")

			mostrarError(
				proveedores.Registrar(ruc, nombre, telefono),
				"Proveedor registrado correctamente.",
			)

		case 2:
			ruc := leerTexto("RUC del proveedor: ")
			fmt.Println(proveedores.ConsultarProveedor(ruc))

		case 3:
			if !verificarPermiso("actualizar") {
				continue
			}

			ruc := leerTexto("RUC del proveedor: ")
			telefono := leerTexto("Nuevo telefono: ")

			mostrarResultado(
				proveedores.ActualizarProveedor(ruc, telefono),
				"Telefono actualizado correctamente.",
			)

		case 4:
			if !verificarPermiso("administrar") {
				continue
			}

			ruc := leerTexto("RUC del proveedor: ")

			mostrarResultado(
				proveedores.EliminarProveedor(ruc),
				"Proveedor eliminado correctamente.",
			)

		case 5:
			lista := proveedores.ListarProveedores()

			if len(lista) == 0 {
				fmt.Println("No existen proveedores registrados.")
			}

			for _, proveedor := range lista {
				fmt.Printf(
					"RUC: %s | Empresa: %s | Telefono: %s\n",
					proveedor.RUC(),
					proveedor.Nombre(),
					proveedor.Telefono(),
				)
			}

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// MODULO 4: GESTION DE VENTAS
func menuVentas() {
	for {
		encabezado("GESTION DE VENTAS")

		fmt.Println("1. Registrar venta")
		fmt.Println("2. Consultar venta")
		fmt.Println("3. Historial de ventas")
		fmt.Println("4. Total de ingresos")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			if !verificarPermiso("vender") {
				continue
			}

			codigo := leerTexto("Codigo del producto: ")
			cantidad := leerEntero("Cantidad a vender: ")

			err := ventas.Registrar(codigo, cantidad)

			if err != nil {
				fmt.Println("ERROR:", err)
				continue
			}

			fmt.Println("EXITO: venta registrada correctamente.")

			fmt.Println(
				ventas.ConsultarVenta(
					ventas.TotalVentasRegistradas(),
				),
			)

			fmt.Println(
				"Stock restante:",
				inventario.ConsultarStock(codigo),
			)

		case 2:
			id := leerEntero("Numero de venta: ")
			fmt.Println(ventas.ConsultarVenta(id))

		case 3:
			fmt.Println(reportes.ReporteVentas())

		case 4:
			fmt.Printf(
				"Ingresos totales: $%.2f\n",
				ventas.TotalIngresos(),
			)

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// MODULO 5: GENERACION DE REPORTES
func menuReportes() {
	for {
		encabezado("GENERACION DE REPORTES")

		fmt.Println("1. Reporte general de inventario")
		fmt.Println("2. Reporte de ventas")
		fmt.Println("3. Reporte de stock bajo")
		fmt.Println("4. Reporte de movimientos")
		fmt.Println("5. Generar reportes mediante interfaces")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			fmt.Println(reportes.ReporteInventario())

		case 2:
			fmt.Println(reportes.ReporteVentas())

		case 3:
			minimo := leerEntero("Stock minimo permitido: ")
			fmt.Println(reportes.ReporteStockBajo(minimo))

		case 4:
			fmt.Println(reportes.ReporteMovimientos())

		case 5:
			// Aplica interfaces y polimorfismo mediante
			// diferentes implementaciones de Reportable.
			fmt.Println(reportes.GenerarTodos())

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// seleccionarRol permite elegir un rol del array disponible.
func seleccionarRol() string {
	roles := usuarios.ListarRoles()

	for i, rol := range roles {
		fmt.Printf("%d. %s\n", i+1, rol)
	}

	opcion := leerEntero("Seleccione el rol: ")

	if opcion >= 1 && opcion <= len(roles) {
		return roles[opcion-1]
	}

	return ""
}

// MODULO 6: GESTION DE USUARIOS
func menuUsuarios() {
	for {
		encabezado("GESTION DE USUARIOS Y ROLES")

		fmt.Println("1. Registrar usuario")
		fmt.Println("2. Consultar usuario")
		fmt.Println("3. Actualizar rol")
		fmt.Println("4. Listar usuarios")
		fmt.Println("5. Cambiar usuario activo (demostracion)")
		fmt.Println("6. Verificar permisos")
		fmt.Println("0. Regresar")

		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			if !verificarPermiso("administrar") {
				continue
			}

			nombre := leerTexto("Nombre del usuario: ")
			rol := seleccionarRol()

			mostrarError(
				usuarios.Registrar(nombre, rol),
				"Usuario registrado correctamente.",
			)

		case 2:
			nombre := leerTexto("Nombre del usuario: ")
			fmt.Println(usuarios.ConsultarUsuario(nombre))

		case 3:
			if !verificarPermiso("administrar") {
				continue
			}

			nombre := leerTexto("Nombre del usuario: ")

			if nombre == usuarioActual {
				fmt.Println("No puede modificar su propio rol activo.")
				continue
			}

			rol := seleccionarRol()

			mostrarError(
				usuarios.CambiarRol(nombre, rol),
				"Rol actualizado correctamente.",
			)

		case 4:
			for _, usuario := range usuarios.ListarUsuarios() {
				fmt.Println(usuario.Detalle())
			}

		case 5:
			// Cambio de usuario para demostrar los roles.
			// No representa una autenticacion real.
			nombre := leerTexto("Nombre del usuario: ")

			usuario, err := usuarios.Buscar(nombre)

			if err != nil {
				fmt.Println("ERROR:", err)
				continue
			}

			usuarioActual = usuario.Nombre()

			fmt.Println("Usuario activo:", usuarioActual)
			fmt.Println("Rol:", usuario.Rol())

			return

		case 6:
			nombre := leerTexto("Nombre del usuario: ")

			acciones := []string{
				"administrar",
				"registrar",
				"actualizar",
				"vender",
				"consultar",
				"reportes",
			}

			for _, accion := range acciones {
				fmt.Printf(
					"%s: %t\n",
					accion,
					usuarios.VerificarPermiso(nombre, accion),
				)
			}

		case 0:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// FUNCION PRINCIPAL DEL SISTEMA
func main() {

	// Usuario administrador inicial para la demostracion.
	err := usuarios.Registrar("Cristina", "Administrador")

	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	for {
		encabezado("SISTEMA DE GESTION DE INVENTARIO Y BODEGA")

		fmt.Println("EQUIPOS DE TELECOMUNICACIONES")
		fmt.Println("------------------------------------------")
		fmt.Println("Usuario activo:", usuarioActual)
		fmt.Println("Rol:", usuarios.ConsultarRol(usuarioActual))
		fmt.Println("------------------------------------------")

		fmt.Println("1. Gestion de productos")
		fmt.Println("2. Control de inventario")
		fmt.Println("3. Gestion de proveedores")
		fmt.Println("4. Gestion de ventas")
		fmt.Println("5. Generacion de reportes")
		fmt.Println("6. Gestion de usuarios y roles")
		fmt.Println("7. Iniciar servicios web API REST")
		fmt.Println("0. Salir del sistema")

		opcion := leerEntero("\nSeleccione una opcion: ")

		switch opcion {
		case 1:
			menuProductos()

		case 2:
			menuInventario()

		case 3:
			menuProveedores()

		case 4:
			menuVentas()

		case 5:
			if verificarPermiso("reportes") {
				menuReportes()
			}

		case 6:
			menuUsuarios()

		case 7:
			if !verificarPermiso("administrar") {
				continue
			}

			encabezado("SERVICIOS WEB API REST")

			if err := api.IniciarServidor(); err != nil {
				fmt.Println("ERROR DEL SERVIDOR:", err)
			}

		case 0:
			encabezado("EJECUCION DEL SISTEMA FINALIZADA")
			fmt.Println("Gracias por utilizar el sistema.")
			return

		default:
			fmt.Println("ERROR: seleccione una opcion valida.")
		}
	}
}
