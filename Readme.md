# Integrantes
- Franko Moraga, franko.moraga@estudiantes.uv.cl
- Max Latuz, max.latuz@estudiantes.uv.cl

# Repositorio de Github

- https://github.com/Frxnks/LenguajesDeProgramacion_Control02.git

# Ejecución Especulativa en Go

Este proyecto implementa un sistema de ejecución especulativa utilizando Go, aprovechando las características de concurrencia del lenguaje como goroutines y channels.


## Descripción

La ejecución especulativa es una técnica de optimización donde se ejecutan múltiples ramas de código en paralelo antes de saber cuál será necesaria. El programa ejecuta dos tareas computacionalmente intensivas (Proof of Work y búsqueda de números primos) mientras evalúa una condición (cálculo de traza de matrices), y una vez determinada, selecciona el resultado de la rama correcta y cancela la otra.

## Requisitos

- Go 1.16 o superior
- Sistema operativo: Windows/Linux
- Biblioteca gonum/plot para generación de gráficos:
  ```bash
  go get gonum.org/v1/plot/...
  ```

## Modos de Ejecución

### 1. Ejecución de `main.go`

Este modo ejecuta 30 pruebas con los parámetros especificados:

```bash
go run main.go -n [dimension] -umbral [valor] -archivo [nombre_archivo]
```

**Parámetros:**
- `-n`      : Dimensión de las matrices para el cálculo de la traza (default: 100)
- `-umbral` : Valor para determinar la rama ganadora (default: 1000)
- `-archivo`: nombre del archivo para guardar las métricas (default: metricas.json)

**Ejemplos:**
```bash
# Ejecución con valores por defecto
go run main.go

# Ejecución con parámetros personalizados
go run main.go -n 2000 -umbral 81000000 -archivo ejemplo.json
```

### 2. Ejecución de `graficos.go`

Este modo genera visualizaciones a partir de un archivo de métricas previamente generado:

```bash
go run graficos.go [archivo_metricas]
```

**Ejemplo:**
```bash
go run graficos.go ejemplo.txt
```

Este comando generará tres tipos de gráficos en el directorio `graficos/`:
1. **histograma.png**: Distribución de tiempos de ejecución
2. **series.png**: Evolución temporal de las ejecuciones
3. **boxplot.png**: Análisis de variabilidad de tiempos

## Estructura del Proyecto

```
T2_LP/
├── main.go             # Implementación principal de la ejecución especulativa
├── graficos.go         # Generación de visualizaciones con gonum/plot
├── go.mod              # Gestión de dependencias
├── go.sum              # Checksums de dependencias
└── graficos/           # Directorio con gráficos generados
    ├── histograma.png
    ├── series.png
    └── boxplot.png
```

## Implementación

El programa implementa dos ramas de ejecución que se ejecutan especulativamente:

1. **Rama A (Proof of Work)**: Simula el proceso de minado de blockchain, buscando un hash que comience con un número específico de ceros.
2. **Rama B (Búsqueda de Primos)**: Encuentra todos los números primos hasta un límite dado.

La decisión entre ramas se basa en el cálculo de la traza de multiplicación de matrices: si es mayor al umbral, gana la rama A; caso contrario, gana la rama B.

## Análisis de Rendimiento

### Metodología
- Se realizan 30 ejecuciones de cada versión (especulativa y secuencial)
- Se miden tiempos de:
  - Ejecución total
  - Cálculo de decisión (traza)
  - Ejecución de cada rama

### Métricas Registradas
1. **Tiempos de Ejecución**
   - Tiempo total
   - Tiempo de la rama ganadora
   - Tiempo de decisión

2. **Información de Ejecución**
   - Rama ganadora
   - Resultado obtenido
   - Valor de traza
   - Parámetros utilizados

### Visualizaciones

1. **Histograma (histograma.png)**
   - Muestra la distribución de frecuencias de los tiempos de ejecución
   - El eje X representa los rangos de tiempo (ms)
   - El eje Y muestra cuántas ejecuciones cayeron en cada rango de tiempo
   - Se muestran superpuestos los datos de las 30 ejecuciones especulativas y las 30 secuenciales
   - Permite visualizar si los tiempos se concentran en ciertos rangos o están más dispersos
   - Facilita la comparación de la variabilidad entre ambos métodos

2. **Series Temporales (series.png)**
   - Muestra la evolución temporal de cada ejecución
   - El eje X representa el número de ejecución (1-30)
   - El eje Y muestra el tiempo que tomó cada ejecución individual
   - Permite observar:
     - Estabilidad del rendimiento a lo largo del tiempo
     - Tendencias o patrones en los tiempos de ejecución
     - Comparación directa entre ejecuciones especulativas y secuenciales
     - Posibles anomalías o fluctuaciones en el rendimiento

3. **BoxPlot (boxplot.png)**
   - Proporciona un resumen estadístico completo de la distribución de tiempos
   - Para cada método (especulativo y secuencial) muestra:
     - La mediana (línea central de la caja)
     - El rango intercuartil (altura de la caja, Q1 a Q3)
     - Los "bigotes" que indican los valores mínimos y máximos (excluyendo valores atípicos)
     - Los valores atípicos (puntos individuales fuera de los bigotes)
   - Permite identificar:
     - La dispersión general de los tiempos
     - La simetría o asimetría de la distribución
     - La presencia de valores extremos
     - Diferencias significativas entre los dos métodos

### Formato de Datos

Las métricas se guardan en formato JSON estructurado:

```json
{
  "tiempoPromedioEspeculativo": 123.45,
  "tiempoPromedioSecuencial": 234.56,
  "speedup": 1.90,
  "ejecucionesEspeculativas": [...],
  "ejecucionesSecuenciales": [...]
}
```

## Resultados y Conclusiones

### Análisis del Speedup

El análisis experimental reveló patrones interesantes en el rendimiento de la ejecución especulativa en relación con los parámetros de entrada:

#### Escenarios con Speedup Negativo (Ejecución Especulativa más Lenta)
- **Matrices Pequeñas**: Con dimensiones ≤ 200
- **Umbrales Bajos**: Valores ≤ 805,000
- **Causa**: En estos casos, la sobrecarga de la paralelización supera el beneficio de la ejecución especulativa
- **Observación**: Estos parámetros fueron elegidos específicamente para lograr una distribución equilibrada de victorias entre las ramas A y B

#### Escenarios con Speedup Positivo (Ejecución Especulativa más Rápida)
- **Matrices Grandes**: Dimensiones ≥ 2000
- **Umbrales Altos**: Valores ≥ 81,000,000
- **Causa**: El mayor tiempo de cómputo justifica la sobrecarga de la paralelización

### Conclusiones Clave

1. **Punto de Inflexión**:
   - Existe un punto crítico en el tamaño de las matrices (≈ 200-2000) donde la ejecución especulativa comienza a ser beneficiosa
   - El umbral también tiene un punto de inflexión significativo (≈ 805,000-81,000,000)

2. **Equilibrio de Ramas**:
   - Los parámetros más bajos fueron seleccionados para garantizar una distribución equitativa entre las ramas A y B
   - Esto permite una evaluación más justa del rendimiento del sistema

3. **Recomendaciones de Uso**:
   - Para problemas pequeños: preferir ejecución secuencial
   - Para problemas grandes: la ejecución especulativa ofrece mejoras significativas
   - El beneficio aumenta con el tamaño del problema

4. **Consideraciones de Diseño**:
   - La elección de parámetros debe considerar no solo el rendimiento sino también la distribución deseada entre ramas
   - La sobrecarga de paralelización debe justificarse con tiempos de cómputo suficientemente largos