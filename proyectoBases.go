package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time" // Buena práctica: usar timeouts

	_ "github.com/godror/godror"
)

// --- Configuración ---
const (
	// DSN (Data Source Name): La cadena de conexión completa.
	dbDSN = "estudiante/sistemas@localhost:1521/xe"
)

// --- Constantes SQL (Consultas SELECT) ---
// (Estas son tus 5 consultas, YA LIMPIAS de espacios invisibles)
const (
	// Nivel 1: Fácil (Consulta con JOIN simple)
	sqlLevel1 = `
		SELECT
		    p.Nombres,
		    p.Apellidos,
		    tp.Nombre_tipo
		FROM
		    PERSONAL_UNIVERSITARIO p
		JOIN
		    TIPO_PERSONAL tp ON p.Id_tipo = tp.id_tipo
	`

	// Nivel 2: Medio (Múltiples JOIN)
	sqlLevel2 = `
		SELECT
		    i.Nombres AS Nombre_Instructor,
		    i.Apellidos AS Apellido_Instructor,
		    s.Nombre AS Nombre_Servicio
		FROM
		    INSTRUCTOR i
		JOIN
		    SERVICIO_INSTRUCTOR si ON i.Identificacion = si.Identificacion
		JOIN
		    SERVICIO s ON si.id_servicio = s.id_servicio
	`

	// Nivel 3: Medio-Difícil (Agregación con GROUP BY y LEFT JOIN)
	sqlLevel3 = `
		SELECT
		    s.Nombre,
		    COUNT(r.Documento_ID) AS Total_Inscritos
		FROM
		    SERVICIO s
		LEFT JOIN
		    REGISTRO r ON s.id_servicio = r.id_servicio
		GROUP BY
		    s.Nombre
		ORDER BY
		    Total_Inscritos DESC
	`

	// Nivel 4: Difícil (Subconsulta con NOT IN)
	sqlLevel4 = `
		SELECT
		    p.Nombres,
		    p.Apellidos
		FROM
		    PERSONAL_UNIVERSITARIO p
		WHERE
		    p.Documento_ID NOT IN (
		        SELECT r.Documento_ID 
		        FROM REGISTRO r
		    )
	`

	// Nivel 5: Mega Difícil (Funciones de Ventana RANK())
	sqlLevel5 = `
		SELECT
		    p.Nombres,
		    p.Apellidos,
		    tp.Nombre_tipo,
		    c.Salario,
		    
		    RANK() OVER (
		        PARTITION BY tp.Nombre_tipo 
		        ORDER BY c.Salario DESC
		    ) AS Ranking_En_Su_Tipo

		FROM
		    PERSONAL_UNIVERSITARIO p
		JOIN
		    TIPO_PERSONAL tp ON p.Id_tipo = tp.id_tipo
		JOIN
		    CONTRATO c ON p.Documento_ID = c.Documento_ID
		ORDER BY
		    tp.Nombre_tipo, 
		    Ranking_En_Su_Tipo
	`
)

// main ahora es el "coordinador". Solo organiza el flujo de trabajo.
func main() {
	// Usamos un timeout general para toda la ejecución
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// --- 1. Conectar ---
	db, err := connectToDB(ctx, dbDSN)
	if err != nil {
		log.Fatalf("Error fatal al conectar a la DB: %v", err)
	}
	defer db.Close()

	fmt.Println("Conectado exitosamente a Oracle XE ✔")

	// =====================================================================
	// --- 2. EJECUTAR CONSULTAS SELECT (NIVELES 1-5) ---
	// =====================================================================
	fmt.Println("\n=====================================================================")
	fmt.Println("INICIANDO CONSULTAS SELECT (NIVELES 1-5)")
	fmt.Println("=====================================================================")

	if err := listStaffByType(ctx, db); err != nil {
		log.Printf("Error [Nivel 1]: %v", err)
	}
	if err := listInstructorsServices(ctx, db); err != nil {
		log.Printf("Error [Nivel 2]: %v", err)
	}
	if err := listServiceEnrollment(ctx, db); err != nil {
		log.Printf("Error [Nivel 3]: %v", err)
	}
	if err := listStaffWithNoService(ctx, db); err != nil {
		log.Printf("Error [Nivel 4]: %v", err)
	}
	if err := listSalaryRank(ctx, db); err != nil {
		log.Printf("Error [Nivel 5]: %v", err)
	}
	fmt.Println("\n--- Consultas SELECT finalizadas ---")


	// =====================================================================
	// --- 3. EJECUTAR DEMO DDL Y DML (PROYECTO) ---
	// =====================================================================
	fmt.Println("\n=====================================================================")
	fmt.Println("INICIANDO DEMO DDL / DML (Tabla PROYECTO)")
	fmt.Println("=====================================================================")
	
	// Esta es la nueva función que hace todo lo que pediste.
	if err := runDDL_DML_Demo(ctx, db); err != nil {
		// Usamos Fatalf aquí porque si la demo falla, queremos saber exactamente dónde.
		log.Fatalf("Fallo en la demostración DDL/DML: %v", err)
	}
	fmt.Println("\n--- Demostración DDL/DML finalizada exitosamente ---")
}

// connectToDB tiene UNA responsabilidad: conectar y verificar la conexión.
func connectToDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("godror", dsn)
	if err != nil {
		return nil, fmt.Errorf("error inicializando el driver: %w", err)
	}
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("no se pudo conectar a Oracle: %w", err)
	}
	return db, nil
}

// =====================================================================
// --- FUNCIONES DE CONSULTA (NIVELES 1-5) ---
// =====================================================================

// Nivel 1: Personal por Tipo
func listStaffByType(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, sqlLevel1)
	if err != nil {
		return fmt.Errorf("fallo QueryContext (Nivel 1): %w", err)
	}
	defer rows.Close()

	fmt.Println("\n=== NIVEL 1: Personal y Tipo ===")
	for rows.Next() {
		var nombres, apellidos, nombreTipo string
		if err := rows.Scan(&nombres, &apellidos, &nombreTipo); err != nil {
			log.Printf("Error al escanear fila (Nivel 1): %v", err)
			continue
		}
		fmt.Printf("- %s %s (%s)\n", nombres, apellidos, nombreTipo)
	}
	return rows.Err()
}

// Nivel 2: Instructores y sus Servicios
func listInstructorsServices(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, sqlLevel2)
	if err != nil {
		return fmt.Errorf("fallo QueryContext (Nivel 2): %w", err)
	}
	defer rows.Close()

	fmt.Println("\n=== NIVEL 2: Instructores y Servicios ===")
	for rows.Next() {
		var nombreInstructor, apellidoInstructor, nombreServicio string
		if err := rows.Scan(&nombreInstructor, &apellidoInstructor, &nombreServicio); err != nil {
			log.Printf("Error al escanear fila (Nivel 2): %v", err)
			continue
		}
		fmt.Printf("- Instructor: %s %s | Imparte: %s\n", nombreInstructor, apellidoInstructor, nombreServicio)
	}
	return rows.Err()
}

// Nivel 3: Conteo de Inscritos por Servicio
func listServiceEnrollment(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, sqlLevel3)
	if err != nil {
		return fmt.Errorf("fallo QueryContext (Nivel 3): %w", err)
	}
	defer rows.Close()

	fmt.Println("\n=== NIVEL 3: Total de Inscritos por Servicio ===")
	for rows.Next() {
		var nombreServicio string
		var totalInscritos int
		if err := rows.Scan(&nombreServicio, &totalInscritos); err != nil {
			log.Printf("Error al escanear fila (Nivel 3): %v", err)
			continue
		}
		fmt.Printf("- Servicio: %s | Total Inscritos: %d\n", nombreServicio, totalInscritos)
	}
	return rows.Err()
}

// Nivel 4: Personal sin ningún servicio
func listStaffWithNoService(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, sqlLevel4)
	if err != nil {
		return fmt.Errorf("fallo QueryContext (Nivel 4): %w", err)
	}
	defer rows.Close()

	fmt.Println("\n=== NIVEL 4: Personal SIN servicios inscritos ===")
	for rows.Next() {
		var nombres, apellidos string
		if err := rows.Scan(&nombres, &apellidos); err != nil {
			log.Printf("Error al escanear fila (Nivel 4): %v", err)
			continue
		}
		fmt.Printf("- %s %s\n", nombres, apellidos)
	}
	return rows.Err()
}

// Nivel 5: Ranking de Salarios por Tipo
func listSalaryRank(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, sqlLevel5)
	if err != nil {
		return fmt.Errorf("fallo QueryContext (Nivel 5): %w", err)
	}
	defer rows.Close()

	fmt.Println("\n=== NIVEL 5: Ranking de Salarios por Tipo de Personal ===")
	for rows.Next() {
		// Variables limpias (sin espacios raros)
		var (
			nombres, apellidos string
			nombreTipo         string
			salario            float64
			ranking            int
		)
		if err := rows.Scan(&nombres, &apellidos, &nombreTipo, &salario, &ranking); err != nil {
			log.Printf("Error al escanear fila (Nivel 5): %v", err)
			continue
		}
		fmt.Printf("- Rank #%d (%s): %s %s | Salario: $%.2f\n", ranking, nombreTipo, nombres, apellidos, salario)
	}
	return rows.Err()
}

// =====================================================================
// === NUEVAS FUNCIONES PARA LA DEMO DDL / DML (AÑADIDAS) ===
// =====================================================================

// runDDL_DML_Demo ejecuta toda la secuencia de creación, inserción y borrado.
func runDDL_DML_Demo(ctx context.Context, db *sql.DB) error {
	
	// --- Paso 0: Limpieza (DDL Opcional) ---
	// Intentamos borrar la tabla por si existía de una ejecución anterior.
	// Ignoramos el error si la tabla no existe (es normal).
	fmt.Println("\n[PASO 0] Limpiando (DROP TABLE si existe)...")
	db.ExecContext(ctx, "DROP TABLE PROYECTO") // No fatal si falla


	// --- PASO 1: DDL (Definición de Datos) ---
	fmt.Println("\n--- Ejecutando DDL (Definición) ---")
	
	// DDL 1: CREATE
	// Usamos 'ExecContext' porque no devuelve filas.
	fmt.Println("[DDL 1] CREATE TABLE PROYECTO...")
	queryCreate := `
		CREATE TABLE PROYECTO (
			CODIGO VARCHAR2(20) PRIMARY KEY,
			NOMBRES VARCHAR2(100),
			APELLIDOS VARCHAR2(100)
		)`
	if _, err := db.ExecContext(ctx, queryCreate); err != nil {
		return fmt.Errorf("fallo DDL 1 (CREATE): %w", err)
	}

	// DDL 2: ALTER
	fmt.Println("[DDL 2] ALTER TABLE PROYECTO ADD EDAD...")
	queryAlterAdd := `ALTER TABLE PROYECTO ADD EDAD NUMBER`
	if _, err := db.ExecContext(ctx, queryAlterAdd); err != nil {
		return fmt.Errorf("fallo DDL 2 (ALTER ADD): %w", err)
	}

	// --- PASO 2: DML (Manipulación de Datos) ---
	fmt.Println("\n--- Ejecutando DML (Manipulación) ---")

	// DML 1, 2, 3: INSERT
	// Insertamos los 3 estudiantes SIN edad (la columna EDAD quedará NULL)
	fmt.Println("[DML 1,2,3] INSERTANDO 3 estudiantes...")
	// Usamos ":1", ":2", ":3" como 'placeholders' para los datos
	queryInsert := `INSERT INTO PROYECTO (CODIGO, NOMBRES, APELLIDOS) VALUES (:1, :2, :3)`
	
	// Estudiante 1
	if _, err := db.ExecContext(ctx, queryInsert, "160005242", "Santiago Andrés", "Walteros Corredor"); err != nil {
		return fmt.Errorf("fallo DML 1 (INSERT SANTIAGO): %w", err)
	}
	// Estudiante 2
	if _, err := db.ExecContext(ctx, queryInsert, "16005206", "Juan Manuel", "Barrera Rivera"); err != nil {
		return fmt.Errorf("fallo DML 2 (INSERT JUAN M): %w", err)
	}
	// Estudiante 3
	if _, err := db.ExecContext(ctx, queryInsert, "160005208", "Juan Diego", "Camacho Muñoz"); err != nil {
		return fmt.Errorf("fallo DML 3 (INSERT JUAN D): %w", err)
	}

	// DML 4: SELECT (Para verificar)
	fmt.Println("\n[DML 4] Verificando datos ANTES del UPDATE:")
	if err := selectFromProyecto(ctx, db); err != nil {
		return err
	}

	// DML 5, 6, 7: UPDATE
	// Actualizamos la edad de cada uno
	fmt.Println("\n[DML 5,6,7] Actualizando edades...")
	queryUpdate := `UPDATE PROYECTO SET EDAD = :1 WHERE CODIGO = :2`

	// DML 5: Santiago
	if _, err := db.ExecContext(ctx, queryUpdate, 18, "160005242"); err != nil {
		return fmt.Errorf("fallo DML 5 (UPDATE SANTIAGO): %w", err)
	}
	// DML 6: Juan Manuel (Pongo 19)
	if _, err := db.ExecContext(ctx, queryUpdate, 19, "16005206"); err != nil {
		return fmt.Errorf("fallo DML 6 (UPDATE JUAN M): %w", err)
	}
	// DML 7: Juan Diego (Pongo 20)
	if _, err := db.ExecContext(ctx, queryUpdate, 20, "160005208"); err != nil {
		return fmt.Errorf("fallo DML 7 (UPDATE JUAN D): %w", err)
	}

	// DML 8: SELECT (Para verificar el UPDATE)
	fmt.Println("\n[DML 8] Verificando datos DESPUÉS del UPDATE:")
	if err := selectFromProyecto(ctx, db); err != nil {
		return err
	}


	// --- PASO 3: DDL Restantes (Para cumplir los 5) ---
	fmt.Println("\n--- Ejecutando DDL restantes ---")

	// DDL 3: ALTER RENAME
	fmt.Println("[DDL 3] ALTER TABLE ... RENAME COLUMN...")
	queryAlterRename := `ALTER TABLE PROYECTO RENAME COLUMN APELLIDOS TO APELLIDOS_COMPLETOS`
	if _, err := db.ExecContext(ctx, queryAlterRename); err != nil {
		return fmt.Errorf("fallo DDL 3 (RENAME): %w", err)
	}
	fmt.Println("   (Columna 'APELLIDOS' renombrada a 'APELLIDOS_COMPLETOS')")

	// DDL 4: TRUNCATE
	fmt.Println("[DDL 4] TRUNCATE TABLE... (Borrando datos)")
	queryTruncate := `TRUNCATE TABLE PROYECTO`
	if _, err := db.ExecContext(ctx, queryTruncate); err != nil {
		return fmt.Errorf("fallo DDL 4 (TRUNCATE): %w", err)
	}
	fmt.Println("   (Datos de la tabla PROYECTO eliminados)")

	// DDL 5: DROP
	fmt.Println("[DDL 5] DROP TABLE... (Borrando tabla)")
	queryDrop := `DROP TABLE PROYECTO`
	if _, err := db.ExecContext(ctx, queryDrop); err != nil {
		return fmt.Errorf("fallo DDL 5 (DROP): %w", err)
	}
	fmt.Println("   (Tabla PROYECTO eliminada)")

	return nil
}

// selectFromProyecto es una función 'ayudante' para verificar los datos.
// (Este es un comando DML tipo SELECT)
func selectFromProyecto(ctx context.Context, db *sql.DB) error {
	// Seleccionamos la columna renombrada "APELLIDOS_COMPLETOS" si existe, si no, "APELLIDOS"
	// Oracle falla si la columna no existe, así que manejamos esto con dos selects.
	
	// Intentamos leer con la nueva columna primero
	querySelect := "SELECT CODIGO, NOMBRES, APELLIDOS_COMPLETOS, EDAD FROM PROYECTO"
	rows, err := db.QueryContext(ctx, querySelect)
	
	// Si falla (ej. porque la columna aún no se ha renombrado), intentamos con la columna original
	if err != nil {
		querySelect = "SELECT CODIGO, NOMBRES, APELLIDOS, EDAD FROM PROYECTO"
		rows, err = db.QueryContext(ctx, querySelect)
		if err != nil {
			return fmt.Errorf("fallo SELECT (ambos intentos): %w", err)
		}
	}
	defer rows.Close()

	for rows.Next() {
		var (
			codigo, nombres, apellidos string
			edad sql.NullInt64 // Usamos NullInt64 por si la edad es NULL
		)
		if err := rows.Scan(&codigo, &nombres, &apellidos, &edad); err != nil {
			return fmt.Errorf("fallo al escanear fila: %w", err)
		}
		
		// Revisamos si la edad es NULL (antes del update)
		if edad.Valid {
			fmt.Printf("   -> Cod: %s, Nombre: %s %s, Edad: %d\n", codigo, nombres, apellidos, edad.Int64)
		} else {
			fmt.Printf("   -> Cod: %s, Nombre: %s %s, Edad: (NULL)\n", codigo, nombres, apellidos)
		}
	}
	return rows.Err()
}