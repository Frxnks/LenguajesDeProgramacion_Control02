package main

import (
	"context"       // Para manejo de cancelación y timeouts
	"crypto/sha256" // Para funciones hash criptográficas
	"encoding/json" // Para codificar/decodificar datos en formato JSON
	"flag"          // Para manejar argumentos de línea de comandos
	"fmt"           // Para funciones de formato y entrada/salida (como printf)
	"math"          // Para funciones matemáticas como Abs
	"math/rand"     // Para generar números aleatorios
	"os"            // Para operaciones del sistema operativo (archivos, etc.)
	"strings"       // Para manipulación de cadenas de texto
	"time"          // Para mediciones de tiempo y duraciones
)

// Estructura para almacenar todos los resultados
type ResultadoCompleto struct {
	TiempoPromedioEspeculativo float64             `json:"tiempoPromedioEspeculativo"`
	TiempoPromedioSecuencial   float64             `json:"tiempoPromedioSecuencial"`
	Speedup                    float64             `json:"speedup"`
	EjecucionesEspeculativas   []MetricasEjecucion `json:"ejecucionesEspeculativas"`
	EjecucionesSecuenciales    []MetricasEjecucion `json:"ejecucionesSecuenciales"`
}

// Estructura para almacenar métricas de una ejecución
type MetricasEjecucion struct {
	Tipo            string  `json:"tipo"`                  // "especulativa" o "secuencial"
	TiempoTotal     float64 `json:"tiempoTotal"`           // tiempo en milisegundos
	TiempoRamaA     float64 `json:"tiempoRamaA,omitempty"` // tiempo en milisegundos
	TiempoRamaB     float64 `json:"tiempoRamaB,omitempty"` // tiempo en milisegundos
	TiempoDecision  float64 `json:"tiempoDecision"`        // tiempo en milisegundos
	RamaGanadora    string  `json:"ramaGanadora"`
	ResultadoFinal  string  `json:"resultadoFinal"`
	ValorTraza      int     `json:"valorTraza"`
	ParametrosInput struct {
		N             int    `json:"n"`
		Umbral        int    `json:"umbral"`
		DificultadPoW int    `json:"dificultadPoW"`
		LimitePrimos  int    `json:"limitePrimos"`
		Archivo       string `json:"archivo"`
		RamaObjetivo  string `json:"ramaObjetivo,omitempty"` // Solo se usa en ejecuciones secuenciales
	} `json:"parametrosInput"`
}

// Estructuras para manejar los resultados de cada rama
type ResultadoRamaA struct {
	hash    string
	nonce   int
	tiempo  time.Duration
	exitoso bool
}

type ResultadoRamaB struct {
	primos  []int
	tiempo  time.Duration
	exitoso bool
}

const (
	DificultadPoW = 5
	LimitePrimos  = 500000
)

// Estructura para manejar los canales de comunicación en la ejecución especulativa
type CanalEspeculativo struct {
	ramaA    chan ResultadoRamaA // Canal para recibir resultados del Proof of Work
	ramaB    chan ResultadoRamaB // Canal para recibir resultados de búsqueda de primos
	decision chan bool           // true si gana rama A, false si gana rama B
}

// Simula la búsqueda de una prueba de trabajo de blockchain.
func SimularProofOfWork(blockData string, dificultad int) (string, int) {
	targetPrefix := strings.Repeat("0", dificultad)
	nonce := 0
	for {
		data := fmt.Sprintf("%s%d", blockData, nonce)
		hashBytes := sha256.Sum256([]byte(data))
		hashString := fmt.Sprintf("%x", hashBytes)
		if strings.HasPrefix(hashString, targetPrefix) {
			return hashString, nonce
		}
		nonce++
	}
}

// Busca todos los números primos hasta un entero max.
func EncontrarPrimos(max int) []int {
	var primes []int
	for i := 2; i < max; i++ {
		isPrime := true
		for j := 2; j*j <= i; j++ {
			if i%j == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			primes = append(primes, i)
		}
	}
	return primes
}

// Multiplica dos matrices NxN y devuelve la traza
func init() {
	// Inicializa el generador de números aleatorios con una semilla basada en el tiempo
	rand.Seed(time.Now().UnixNano())
}

func CalcularTrazaDeProductoDeMatrices(n int) int {
	m1 := make([][]int, n)
	m2 := make([][]int, n)
	for i := 0; i < n; i++ {
		m1[i] = make([]int, n)
		m2[i] = make([]int, n)
		for j := 0; j < n; j++ {
			m1[i][j] = rand.Intn(10)
			m2[i][j] = rand.Intn(10)
		}
	}
	trace := 0
	for i := 0; i < n; i++ {
		sum := 0
		for k := 0; k < n; k++ {
			sum += m1[i][k] * m2[k][i]
		}
		trace += sum
	}
	return trace
}

// Ejecuta el calculo de forma secuencial (sin especulación)
func ejecutarSecuencial(n, umbral int) MetricasEjecucion {
	metricas := MetricasEjecucion{Tipo: "secuencial"}
	inicio := time.Now()

	// Primero se calcula la condición de decisión (traza)
	inicioDecision := time.Now()
	traza := CalcularTrazaDeProductoDeMatrices(n)
	metricas.TiempoDecision = float64(time.Since(inicioDecision).Nanoseconds()) / 1e6
	metricas.ValorTraza = traza // Guardamos el valor de la traza

	// Despues de calcular la traza, se decide qué rama ejecutar, solo una de ellas
	if traza > umbral {
		// Ejecutar rama A
		fmt.Printf("Rama A seleccionada porque traza (%d) > umbral (%d)\n", traza, umbral)
		metricas.RamaGanadora = "A"
		inicioRama := time.Now()
		hash, nonce := SimularProofOfWork("bloque1", DificultadPoW)
		metricas.TiempoRamaA = float64(time.Since(inicioRama).Nanoseconds()) / 1e6
		metricas.ResultadoFinal = fmt.Sprintf("Hash encontrado: %s con nonce: %d (%.2f ms)",
			hash, nonce, metricas.TiempoRamaA)
	} else {
		// Ejecutar rama B
		fmt.Printf("Rama B seleccionada porque traza (%d) <= umbral (%d)\n", traza, umbral)
		metricas.RamaGanadora = "B"
		inicioRama := time.Now()
		primos := EncontrarPrimos(LimitePrimos)
		metricas.TiempoRamaB = float64(time.Since(inicioRama).Nanoseconds()) / 1e6
		metricas.ResultadoFinal = fmt.Sprintf("Cantidad de primos encontrados: %d (%.2f ms)",
			len(primos), metricas.TiempoRamaB)
	}

	// El tiempo total es, tiempo_decisión + tiempo_rama_elegida
	metricas.TiempoTotal = float64(time.Since(inicio).Nanoseconds()) / 1e6
	return metricas
}

// Guarda las métricas en el archivo especificado
func guardarMetricas(metricas []MetricasEjecucion, nombreArchivo string) error {
	// Separa las métricas en especulativas y secuenciales
	especulativas := []MetricasEjecucion{}
	secuenciales := []MetricasEjecucion{}

	for _, m := range metricas {
		if m.Tipo == "especulativa" {
			especulativas = append(especulativas, m)
		} else {
			secuenciales = append(secuenciales, m)
		}
	}

	// Calcula el promedios y speedup
	promedioEsp, promedioSec, speedup := calcularEstadisticas(metricas)

	// Se crea la estructura de resultado completo
	resultado := ResultadoCompleto{
		TiempoPromedioEspeculativo: promedioEsp,
		TiempoPromedioSecuencial:   promedioSec,
		Speedup:                    speedup,
		EjecucionesEspeculativas:   especulativas,
		EjecucionesSecuenciales:    secuenciales,
	}

	// Convertir a JSON con indentación
	datos, err := json.MarshalIndent(resultado, "", "  ")
	if err != nil {
		return fmt.Errorf("error al convertir métricas a JSON: %v", err)
	}

	// Guardar en archivo con permisos 0644
	err = os.WriteFile(nombreArchivo, datos, 0644)
	if err != nil {
		return fmt.Errorf("error al guardar métricas en archivo: %v", err)
	}

	return nil
}

// calcularEstadisticas calcula el promedio y speedup de las ejecuciones
func calcularEstadisticas(metricas []MetricasEjecucion) (promedioEspeculativo, promedioSecuencial float64, speedup float64) {
	var sumEspeculativo, sumSecuencial float64
	var countEsp, countSec int

	// Separa y suma los tiempos por tipo de ejecución (especulativa/secuencial)
	for _, m := range metricas {
		if m.Tipo == "especulativa" {
			sumEspeculativo += m.TiempoTotal
			countEsp++
		} else {
			sumSecuencial += m.TiempoTotal
			countSec++
		}
	}

	// Calcula los promedios dividiendo por el número de ejecuciones de cada tipo
	if countEsp > 0 {
		promedioEspeculativo = sumEspeculativo / float64(countEsp)
	}
	if countSec > 0 {
		promedioSecuencial = sumSecuencial / float64(countSec)
	}

	// Un speedup > 1 significa que la ejecución especulativa es más rápida
	if promedioEspeculativo > 0 {
		speedup = promedioSecuencial / promedioEspeculativo
	}

	return
}

// ejecutarRamaA ejecuta la simulación de Proof of Work
func ejecutarRamaA(ctx context.Context, canal chan ResultadoRamaA) {
	inicio := time.Now()
	resultado := ResultadoRamaA{exitoso: false}

	// Crea un canal para recibir el resultado de la goroutine (el resultado del PoW)
	done := make(chan struct {
		hash  string
		nonce int
	})

	go func() {
		// Ejecuta el PoW en una goroutine separada
		hash, nonce := SimularProofOfWork("bloque1", DificultadPoW)
		done <- struct {
			hash  string
			nonce int
		}{hash, nonce}
	}()

	// Espera por uno de dos eventos
	select {
	// Señal de cancelación (ctx.Done) si esta rama pierde 	
	case <-ctx.Done():
		// La rama es cancelada, pero espera un momento por si termina pronto
		select {
		case res := <-done:
			// La goroutine terminó justo después de la cancelación
			resultado.hash = res.hash
			resultado.nonce = res.nonce
			resultado.exitoso = false // Marcamos como no exitoso porque fue cancelada
			resultado.tiempo = time.Since(inicio)
		case <-time.After(1 * time.Millisecond):
			// Timeout corto, la goroutine no terminó a tiempo
			resultado.tiempo = time.Since(inicio)
		}
		canal <- resultado
	// Resultado exitoso del PoW	
	case res := <-done:
		// La rama completo exitosamente antes de ser cancelada
		resultado.hash = res.hash
		resultado.nonce = res.nonce
		resultado.exitoso = true
		resultado.tiempo = time.Since(inicio)
		canal <- resultado
	}
}

// ejecutarRamaB ejecuta la búsqueda de números primos
func ejecutarRamaB(ctx context.Context, canal chan ResultadoRamaB) {
	inicio := time.Now()
	resultado := ResultadoRamaB{exitoso: false}

	// Crear un canal para recibir el resultado de la goroutine (para cuando termina la búsqueda)
	done := make(chan bool)

	// Ejecuta la búsqueda de primos en una goroutine separada
	go func() {
		primos := EncontrarPrimos(LimitePrimos)
		resultado.primos = primos
		resultado.exitoso = true
		done <- true
	}()

	// Espera por uno de dos eventos
	select {
	// Señal de cancelación (ctx.Done) si esta rama pierde
	case <-ctx.Done():
		// La rama fue cancelada
		resultado.tiempo = time.Since(inicio)
		canal <- resultado
	// Señal de completado cuando encuentra todos los primos	
	case <-done:
		// La rama completó exitosamente
		resultado.tiempo = time.Since(inicio)
		canal <- resultado
	}
}

// Implementa la ejecución especulativa con paralelismo
func ejecutarEspeculativa(n, umbral int) MetricasEjecucion {
	metricas := MetricasEjecucion{Tipo: "especulativa"}
	inicio := time.Now()

	// Crear los canales para la comunicación
	canales := CanalEspeculativo{
		ramaA:    make(chan ResultadoRamaA),
		ramaB:    make(chan ResultadoRamaB),
		decision: make(chan bool),
	}

	// Crear un contexto cancelable para poder detener las ramas perdedoras
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	// Goroutine 1: Ejecuta Rama A (Proof of Work) en paralelo
	go ejecutarRamaA(ctx, canales.ramaA)

	// Goroutine 2: Ejecuta Rama B (Búsqueda de primos) en paralelo
	go ejecutarRamaB(ctx, canales.ramaB)

	// Goroutine 3: Calcula la decisión (traza de matrices) en paralelo
	inicioDecision := time.Now()
	go func() {
		traza := CalcularTrazaDeProductoDeMatrices(n)
		metricas.ValorTraza = traza
		// Envia decisión: true si Rama A gana (traza > umbral), false si Rama B gana
		canales.decision <- traza > umbral
	}()

	// Se bloquea aquí hasta que la goroutine de decisión termine
	ramaAGana := <-canales.decision // Espera bloqueante por la decisión
	metricas.TiempoDecision = float64(time.Since(inicioDecision).Nanoseconds()) / 1e6

	// Se muestra qué rama se seleccionó y por qué
	if ramaAGana {
		fmt.Printf("Rama A seleccionada porque traza (%d) > umbral (%d)\n", metricas.ValorTraza, umbral)
	} else {
		fmt.Printf("Rama B seleccionada porque traza (%d) <= umbral (%d)\n", metricas.ValorTraza, umbral)
	}

	if ramaAGana {
		metricas.RamaGanadora = "A"
		// Se espera el resultado de la rama A (la ganadora)
		resultadoA := <-canales.ramaA
		metricas.TiempoRamaA = float64(resultadoA.tiempo.Nanoseconds()) / 1e6
		// Siempre guardar el resultado, sea exitoso o no
		if resultadoA.exitoso {
			metricas.ResultadoFinal = fmt.Sprintf("Hash encontrado: %s con nonce: %d (%.2f ms)",
				resultadoA.hash, resultadoA.nonce,
				float64(resultadoA.tiempo.Nanoseconds())/1e6)
		} else {
			// Si hay hash y nonce disponibles (aunque la rama fue cancelada), mostrarlos
			if resultadoA.hash != "" {
				metricas.ResultadoFinal = fmt.Sprintf("Hash encontrado: %s con nonce: %d - Rama A completada (%.2f ms)",
					resultadoA.hash, resultadoA.nonce,
					float64(resultadoA.tiempo.Nanoseconds())/1e6)
			} else {
				metricas.ResultadoFinal = fmt.Sprintf("Rama A cancelada o no exitosa (%.2f ms)",
					float64(resultadoA.tiempo.Nanoseconds())/1e6)
			}
		}
		// Se cancela la rama B (la que perdió)
		cancelar()
		<-canales.ramaB // Esperar que la rama B termine
	} else {
		metricas.RamaGanadora = "B"
		// Se espera el resultado de la rama B (la ganadora)
		resultadoB := <-canales.ramaB
		metricas.TiempoRamaB = float64(resultadoB.tiempo.Nanoseconds()) / 1e6
		// Siempre guardar el resultado, sea exitoso o no
		if resultadoB.exitoso {
			metricas.ResultadoFinal = fmt.Sprintf("Cantidad de primos encontrados: %d (%.2f ms)",
				len(resultadoB.primos),
				float64(resultadoB.tiempo.Nanoseconds())/1e6)
		} else {
			metricas.ResultadoFinal = fmt.Sprintf("Rama B cancelada o no exitosa (%.2f ms)",
				float64(resultadoB.tiempo.Nanoseconds())/1e6)
		}
		// Se cancela la rama A (la que perdió)
		cancelar()
		<-canales.ramaA // Esperar que la rama A termine
	}

	metricas.TiempoTotal = float64(time.Since(inicio).Nanoseconds()) / 1e6
	return metricas
}

func main() {
	// Definir los flags para los parámetros de entrada
	n := flag.Int("n", 100, "Dimensión de las matrices para el cálculo de la traza")
	umbral := flag.Int("umbral", 1000, "Valor umbral para determinar la rama ganadora")
	nombreArchivo := flag.String("archivo", "metricas.json", "Nombre del archivo para guardar las métricas")

	flag.Parse()

	const numEjecuciones = 30
	metricas := make([]MetricasEjecucion, 0, numEjecuciones*2)

	// Realizar ejecuciones especulativas
	fmt.Printf("\nRealizando %d ejecuciones especulativas...\n", numEjecuciones)
	for i := 0; i < numEjecuciones; i++ {
		metrica := ejecutarEspeculativa(*n, *umbral)
		metrica.ParametrosInput.N = *n
		metrica.ParametrosInput.Umbral = *umbral
		metrica.ParametrosInput.DificultadPoW = DificultadPoW
		metrica.ParametrosInput.LimitePrimos = LimitePrimos
		metrica.ParametrosInput.Archivo = *nombreArchivo
		metricas = append(metricas, metrica)
		fmt.Printf("Ejecución especulativa %d completada: %.2f ms\n", i+1, metrica.TiempoTotal)
	}

	// Realizar ejecuciones secuenciales
	fmt.Printf("\nRealizando %d ejecuciones secuenciales...\n", numEjecuciones)
	for i := 0; i < numEjecuciones; i++ {
		metrica := ejecutarSecuencial(*n, *umbral)
		metrica.ParametrosInput.N = *n
		metrica.ParametrosInput.Umbral = *umbral
		metrica.ParametrosInput.DificultadPoW = DificultadPoW
		metrica.ParametrosInput.LimitePrimos = LimitePrimos
		metrica.ParametrosInput.Archivo = *nombreArchivo
		metricas = append(metricas, metrica)
		fmt.Printf("Ejecución secuencial %d completada: %.2f ms\n", i+1, metrica.TiempoTotal)
	}

	// Calcular y mostrar estadísticas
	promedioEsp, promedioSec, speedup := calcularEstadisticas(metricas)

	// Calcular estadísticas adicionales por separado
	var countRamaA_Esp, countRamaB_Esp int
	var countRamaA_Sec, countRamaB_Sec int
	var sumDecisionEsp, sumDecisionSec float64

	for _, m := range metricas {
		if m.Tipo == "especulativa" {
			sumDecisionEsp += m.TiempoDecision
			if m.RamaGanadora == "A" {
				countRamaA_Esp++
			} else {
				countRamaB_Esp++
			}
		} else if m.Tipo == "secuencial" {
			sumDecisionSec += m.TiempoDecision
			if m.RamaGanadora == "A" {
				countRamaA_Sec++
			} else {
				countRamaB_Sec++
			}
		}
	}

	promedioDecisionEsp := sumDecisionEsp / float64(numEjecuciones)
	promedioDecisionSec := sumDecisionSec / float64(numEjecuciones)

	// Imprimir resumen detallado
	fmt.Printf("\n" + strings.Repeat("=", 70))
	fmt.Printf("\n              CONFIGURACIÓN DEL EXPERIMENTO")
	fmt.Printf("\n" + strings.Repeat("=", 70))
	fmt.Printf("\n   -> Tamaño matriz (n):       %d", *n)
	fmt.Printf("\n   -> Umbral decisión:         %d", *umbral)
	fmt.Printf("\n   -> Dificultad PoW (Rama A): %d ceros", DificultadPoW)
	fmt.Printf("\n   -> Límite primos (Rama B):  %d", LimitePrimos)
	fmt.Printf("\n   -> Número de ejecuciones:   %d por método", numEjecuciones)

	fmt.Printf("\n\n" + strings.Repeat("=", 70))
	fmt.Printf("\n              ESTADÍSTICAS EJECUCIÓN ESPECULATIVA")
	fmt.Printf("\n" + strings.Repeat("=", 70))
	fmt.Printf("\n   -> Tiempo promedio total:      %.2f ms", promedioEsp)
	fmt.Printf("\n   -> Tiempo promedio decisión:   %.2f ms", promedioDecisionEsp)
	fmt.Printf("\n   -> Rama A (PoW) ganó:          %d veces (%.1f%%)", countRamaA_Esp, float64(countRamaA_Esp)/float64(numEjecuciones)*100)
	fmt.Printf("\n   -> Rama B (Primos) ganó:       %d veces (%.1f%%)", countRamaB_Esp, float64(countRamaB_Esp)/float64(numEjecuciones)*100)

	fmt.Printf("\n\n" + strings.Repeat("=", 70))
	fmt.Printf("\n              ESTADÍSTICAS EJECUCIÓN SECUENCIAL")
	fmt.Printf("\n" + strings.Repeat("=", 70))
	fmt.Printf("\n   -> Tiempo promedio total:      %.2f ms", promedioSec)
	fmt.Printf("\n   -> Tiempo promedio decisión:   %.2f ms", promedioDecisionSec)
	fmt.Printf("\n   -> Rama A (PoW) ejecutada:     %d veces (%.1f%%)", countRamaA_Sec, float64(countRamaA_Sec)/float64(numEjecuciones)*100)
	fmt.Printf("\n   -> Rama B (Primos) ejecutada:  %d veces (%.1f%%)", countRamaB_Sec, float64(countRamaB_Sec)/float64(numEjecuciones)*100)

	fmt.Printf("\n\n" + strings.Repeat("=", 70))
	fmt.Printf("\n              COMPARACIÓN Y SPEEDUP")
	fmt.Printf("\n" + strings.Repeat("=", 70))
	diferenciaPorcentual := ((promedioSec - promedioEsp) / promedioSec) * 100

	if speedup < 1 {
		fmt.Printf("\n   -> Speedup:                    %.2fx", speedup)
		fmt.Printf("\n   -> Rendimiento:                %.1f%% MÁS LENTO", math.Abs(diferenciaPorcentual))
	} else {
		fmt.Printf("\n   -> Speedup:                    %.2fx", speedup)
		fmt.Printf("\n   -> Rendimiento:                %.1f%% MÁS RÁPIDO", diferenciaPorcentual)
	}
	fmt.Printf("\n")

	// Guardar métricas en archivo
	if err := guardarMetricas(metricas, *nombreArchivo); err != nil {
		fmt.Printf("\nError al guardar métricas: %v\n", err)
	} else {
		fmt.Printf("\nMétricas guardadas en archivo: %s\n", *nombreArchivo)
	}
}
