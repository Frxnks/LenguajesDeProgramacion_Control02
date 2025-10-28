package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// Paleta de colores profesional
var (
	colorAzul      = color.RGBA{R: 52, 	G: 152, B: 219, A: 255}	// Azul vibrante
	colorRojo      = color.RGBA{R: 231, G: 76, 	B: 60, 	A: 255}	// Rojo coral
	colorAzulClaro = color.RGBA{R: 52, 	G: 152, B: 219, A: 180} // Azul claro
	colorRojoClaro = color.RGBA{R: 231, G: 76, 	B: 60, 	A: 180} // Rojo claro
	colorGris      = color.RGBA{R: 149, G: 165, B: 166, A: 255} // Gris
)

// Estructuras para leer el JSON
type MetricasEjecucion struct {
	Tipo            string  `json:"tipo"`
	TiempoTotal     float64 `json:"tiempoTotal"`
	TiempoRamaA     float64 `json:"tiempoRamaA,omitempty"`
	TiempoRamaB     float64 `json:"tiempoRamaB,omitempty"`
	TiempoDecision  float64 `json:"tiempoDecision"`
	RamaGanadora    string  `json:"ramaGanadora"`
	ResultadoFinal  string  `json:"resultadoFinal"`
	ValorTraza      int     `json:"valorTraza"`
	ParametrosInput struct {
		N             int    `json:"n"`
		Umbral        int    `json:"umbral"`
		DificultadPoW int    `json:"dificultadPoW,omitempty"`
		LimitePrimos  int    `json:"limitePrimos,omitempty"`
		Archivo       string `json:"archivo"`
		RamaObjetivo  string `json:"ramaObjetivo,omitempty"`
	} `json:"parametrosInput"`
}

type ResultadoExperimento struct {
	TiempoPromedioEspeculativo float64             `json:"tiempoPromedioEspeculativo"`
	TiempoPromedioSecuencial   float64             `json:"tiempoPromedioSecuencial"`
	Speedup                    float64             `json:"speedup"`
	EjecucionesEspeculativas   []MetricasEjecucion `json:"ejecucionesEspeculativas"`
	EjecucionesSecuenciales    []MetricasEjecucion `json:"ejecucionesSecuenciales"`
}

const directorioGraficos = "graficos"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run graficos_standalone.go <NombreArchivo>.json")
		fmt.Println("Ejemplo: go run graficos_standalone.go metricas.json")
		os.Exit(1)
	}

	archivoEntrada := os.Args[1]
	fmt.Printf("Leyendo: %s\n", archivoEntrada)

	data, err := os.ReadFile(archivoEntrada)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Parsear JSON
	var resultado ResultadoExperimento
	var metricas []MetricasEjecucion

	if err := json.Unmarshal(data, &resultado); err == nil {
		metricas = append(resultado.EjecucionesEspeculativas, resultado.EjecucionesSecuenciales...)
		fmt.Println("Experimento completo")
	} else if err := json.Unmarshal(data, &metricas); err != nil {
		fmt.Printf("Error al leer: %v\n", err)
		os.Exit(1)
	} else {
		fmt.Println("Métricas individuales")
	}

	if len(metricas) == 0 {
		fmt.Println("Sin datos")
		os.Exit(1)
	}

	// Crear directorio
	os.MkdirAll(directorioGraficos, 0755)
	fmt.Printf("%d ejecuciones\n\n", len(metricas))

	// Separar por tipo
	var especulativas, secuenciales []MetricasEjecucion
	for _, m := range metricas {
		if m.Tipo == "especulativa" {
			especulativas = append(especulativas, m)
		} else if m.Tipo == "secuencial" {
			secuenciales = append(secuenciales, m)
		}
	}

	fmt.Println("Generando gráficos...")

	// Generar gráficos
	graficos := []struct {
		nombre  string
		funcion func() error
	}{
		{"Histograma", 	func() error { return grafico_Histograma(especulativas, secuenciales) }},
		{"Series", 		func() error { return grafico_Series(especulativas, secuenciales) }},
		{"BoxPlot", 	func() error { return grafico_BoxPlot(especulativas, secuenciales) }},
	}

	for _, g := range graficos {
		if err := g.funcion(); err != nil {
			fmt.Printf("%s - Error: %v\n", g.nombre, err)
		} else {
			fmt.Printf("%s\n", g.nombre)
		}
	}

	fmt.Printf("\nGráficos en: %s/\n", directorioGraficos)
}

// Histograma Superpuesto
func grafico_Histograma(esp, sec []MetricasEjecucion) error {
	p := plot.New()
	p.Title.Text = "Distribución de Tiempos"
	p.X.Label.Text = "Tiempo (ms)"
	p.Y.Label.Text = "Frecuencia"
	p.Title.TextStyle.Font.Size = vg.Points(18)
	p.X.Label.TextStyle.Font.Size = vg.Points(14)
	p.Y.Label.TextStyle.Font.Size = vg.Points(14)

	// Extraer tiempos
	tSec := make(plotter.Values, len(sec))
	for i, m := range sec {
		tSec[i] = m.TiempoTotal
	}

	tEsp := make(plotter.Values, len(esp))
	for i, m := range esp {
		tEsp[i] = m.TiempoTotal
	}

	// Histogramas
	hSec, _ := plotter.NewHist(tSec, 12)
	hSec.FillColor = colorAzulClaro
	hSec.LineStyle.Width = vg.Points(0)

	hEsp, _ := plotter.NewHist(tEsp, 12)
	hEsp.FillColor = colorRojoClaro
	hEsp.LineStyle.Width = vg.Points(0)

	p.Add(hSec, hEsp)
	p.Legend.Add("Secuencial", hSec)
	p.Legend.Add("Especulativa", hEsp)
	p.Legend.Top = true
	p.Legend.TextStyle.Font.Size = vg.Points(12)

	return p.Save(11*vg.Inch, 6*vg.Inch, filepath.Join(directorioGraficos, "histograma.png"))
}

// Series Temporales Limpias
func grafico_Series(esp, sec []MetricasEjecucion) error {
	p := plot.New()
	p.Title.Text = "Evolución de Tiempos"
	p.X.Label.Text = "Ejecución #"
	p.Y.Label.Text = "Tiempo (ms)"
	p.Title.TextStyle.Font.Size = vg.Points(18)
	p.X.Label.TextStyle.Font.Size = vg.Points(14)
	p.Y.Label.TextStyle.Font.Size = vg.Points(14)

	// Aumentar cantidad de ticks en los ejes
	p.X.Tick.Marker = plot.ConstantTicks(generateTicks(1, float64(len(sec)), 10))
	p.Y.Tick.Marker = plot.DefaultTicks{}

	// Puntos secuenciales
	ptsSec := make(plotter.XYs, len(sec))
	for i, m := range sec {
		ptsSec[i].X = float64(i + 1)
		ptsSec[i].Y = m.TiempoTotal
	}

	// Puntos especulativos
	ptsEsp := make(plotter.XYs, len(esp))
	for i, m := range esp {
		ptsEsp[i].X = float64(i + 1)
		ptsEsp[i].Y = m.TiempoTotal
	}

	// Líneas suaves
	lineSec, _ := plotter.NewLine(ptsSec)
	lineSec.Color = colorAzul
	lineSec.Width = vg.Points(2.5)

	lineEsp, _ := plotter.NewLine(ptsEsp)
	lineEsp.Color = colorRojo
	lineEsp.Width = vg.Points(2.5)

	p.Add(lineSec, lineEsp)
	p.Legend.Add("Secuencial", lineSec)
	p.Legend.Add("Especulativa", lineEsp)
	p.Legend.Top = true
	p.Legend.TextStyle.Font.Size = vg.Points(12)

	return p.Save(12*vg.Inch, 6*vg.Inch, filepath.Join(directorioGraficos, "series.png"))
}

// Función auxiliar para generar ticks personalizados en los ejes.
func generateTicks(min, max float64, n int) []plot.Tick {
	ticks := make([]plot.Tick, n)
	step := (max - min) / float64(n-1)
	for i := 0; i < n; i++ {
		val := min + float64(i)*step
		ticks[i] = plot.Tick{Value: val, Label: fmt.Sprintf("%.0f", val)}
	}
	return ticks
}

// BoxPlot Limpio
func grafico_BoxPlot(esp, sec []MetricasEjecucion) error {
	p := plot.New()
	p.Title.Text = "Variabilidad"
	p.Y.Label.Text = "Tiempo (ms)"
	p.Title.TextStyle.Font.Size = vg.Points(18)
	p.Y.Label.TextStyle.Font.Size = vg.Points(14)

	// Aumentar cantidad de ticks en el eje Y
	p.Y.Tick.Marker = plot.DefaultTicks{}

	// Extraer tiempos
	tSec := make(plotter.Values, len(sec))
	for i, m := range sec {
		tSec[i] = m.TiempoTotal
	}

	tEsp := make(plotter.Values, len(esp))
	for i, m := range esp {
		tEsp[i] = m.TiempoTotal
	}

	// BoxPlots más anchos y más juntos
	boxSec, _ := plotter.NewBoxPlot(vg.Points(60), 0, tSec)
	boxSec.FillColor = colorAzulClaro
	boxSec.Width = vg.Points(60)

	boxEsp, _ := plotter.NewBoxPlot(vg.Points(60), 1, tEsp)
	boxEsp.FillColor = colorRojoClaro
	boxEsp.Width = vg.Points(60)

	p.Add(boxSec, boxEsp)
	p.NominalX("Secuencial", "Especulativa")
	p.X.Tick.Label.Font.Size = vg.Points(13)

	return p.Save(8*vg.Inch, 6*vg.Inch, filepath.Join(directorioGraficos, "boxplot.png"))
}
