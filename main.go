package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type CutDef struct {
	Name        string
	Ratio       float64
	Factor      float64
	Description string
	Markets     []CutMarketName
}

type CutMarketName struct {
	Country string
	Name    string
}

type ComponentDef struct {
	Name       string
	Ratio      float64
	Factor     float64
	FixedPrice float64
}

type Profile struct {
	State             string
	Subtype           string
	Label             string
	Description       string
	SuggestedBuyPrice float64
	CutsYield         float64
	Components        []ComponentDef
}

type CalculatedComponent struct {
	Name      string
	Ratio     float64
	WeightKg  float64
	UnitPrice float64
	Amount    float64
}

type CalculatedCut struct {
	GroupName string
	Name      string
	Market    string
	Ratio     float64
	WeightKg  float64
	UnitPrice float64
	Amount    float64
}

type Result struct {
	Profile            Profile
	Market             string
	MarketLabel        string
	AnimalCount        int
	InputWeightKg      float64
	BuyPricePerKg      float64
	BaseSalePricePerKg float64
	OperatingCost      float64
	Components         []CalculatedComponent
	Cuts               []CalculatedCut
	TotalCutsWeightKg  float64
	TotalByproductKg   float64
	TotalWasteKg       float64
	PurchaseAmount     float64
	InventoryOutputKg  float64
	EstimatedRevenue   float64
	Profit             float64
	MarginPercent      float64
	LossPercent        float64
	ExportQuery        string
	ExportURL          string
	DetailURL          string
	GeneratedAt        string
}

type HomeData struct {
	Today string
}

type CalculatorData struct {
	State          string
	StateES        string
	Profiles       []Profile
	Cuts           []CutDef
	Market         string
	MarketOptions  []string
	StateNarrative string
	Error          string
}

type SelectionOption struct {
	State       string
	Title       string
	Description string
	Image       string
}

type SelectionData struct {
	Options []SelectionOption
}

type ResultPageData struct {
	Result Result
}

type CatalogPageData struct {
	State         string
	StateES       string
	Market        string
	MarketLabel   string
	MarketOptions []string
	Cuts          []CutDef
}

type Templates struct {
	home       *template.Template
	selection  *template.Template
	calculator *template.Template
	catalog    *template.Template
	detail     *template.Template
	result     *template.Template
	historial  *template.Template
}

var cutDefs = []CutDef{
	{
		Name:        "Falda",
		Ratio:       0.095,
		Factor:      0.92,
		Description: "Cortes delgados y fibrosos con alta rotacion comercial.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Arrachera de Lomo o Arrachera Gallo · Arrachera · Arrachera Delgada de Diafragma · Falda · Concha de Falda · Falda Interna · Falda Externa"},
			{Country: "USA", Name: "Thick Skirt · Inside Skirt · Thin Skirt · Thin Flank · Flank Steak · Internal Flank Plate · External Flank Plate"},
			{Country: "ARG", Name: "Entraña Gruesa · Entraña Interna o Falsa Entraña · Entraña Fina · Vacio · Bife de Vacio · Bife Grande de Vacio · Bife Chico de Vacio"},
		},
	},
	{
		Name:        "Lomo",
		Ratio:       0.08,
		Factor:      1.45,
		Description: "Zona premium con alto valor por kilo y mejor margen.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "New York · Filete · Filete de Res con Hueso"},
			{Country: "USA", Name: "Striploin · Tenderloin · Bone In Tenderloin"},
			{Country: "ARG", Name: "Bife Angosto · Lomo · Cabreria"},
		},
	},
	{
		Name:        "Costillar",
		Ratio:       0.095,
		Factor:      1.24,
		Description: "Rib eye, chuletón y costilla con fuerte salida en parrilla.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Centro de Rib Eye · Rib Eye · Chuleton · Rib Eye con Hueso o Corte Frances · Costilla o Aguja Nortena"},
			{Country: "USA", Name: "Rib Eye Roll · Rib Eye Lip On · Prime Rib · Cowboy o Rib Eye Bone In o Tomahawk · Short Rib"},
			{Country: "ARG", Name: "Ojo de Bife · Bife de Chorizo o Churrasco · Bife Ancho · Bife Ancho con Hueso · Asado de Tira"},
		},
	},
	{
		Name:        "Aguayon",
		Ratio:       0.09,
		Factor:      1.14,
		Description: "Sirloin y picanha para cortes de buen rendimiento y precio.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Tapa de Aguayon · Aguayon · Aguayon sin Tapa · Empuje"},
			{Country: "USA", Name: "Sirloin Cap · Center Cut Sirloin · Top Sirloin · Tri Tip"},
			{Country: "ARG", Name: "Tapa de Cuadril · Corazon de Cuadril · Cuadril sin Tapa · Colita de Cuadril"},
			{Country: "BRA", Name: "Picahna"},
		},
	},
	{
		Name:        "Espaldilla",
		Ratio:       0.26,
		Factor:      0.93,
		Description: "Bloque voluminoso para molida, fileteado y cortes de batalla.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Rollo de Diezmillo · Diezmillo · Planchuela · Jiel"},
			{Country: "USA", Name: "Chuck Roll · Top Blade · Shoulder Clod · Chuck Tender"},
			{Country: "ARG", Name: "Aguja · Marucha · Carnaza de Paleta · Chingolo"},
		},
	},
	{
		Name:        "Pecho",
		Ratio:       0.06,
		Factor:      0.84,
		Description: "Brisket y pescuezo orientados a coccion lenta y proceso.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Pecho · Pescuezo"},
			{Country: "USA", Name: "Brisket · Neck"},
			{Country: "ARG", Name: "Pecho · Cogote"},
		},
	},
	{
		Name:        "Pierna",
		Ratio:       0.27,
		Factor:      1.02,
		Description: "Pulpas y cuete para alta salida en bistec y porcionado.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Pulpa Bola o Centro · Pulpa Negra o Cara · Pulpa Blanca o Contra · Cuete"},
			{Country: "USA", Name: "Silverside Round · Inside Round · Outside Round · Eye Round"},
			{Country: "ARG", Name: "Nalga de Afuera · Nalga de Adentro · Cuadrada · Peceto"},
		},
	},
	{
		Name:        "Chambarete",
		Ratio:       0.04,
		Factor:      0.72,
		Description: "Corte con hueso para caldo, coccion y venta popular.",
		Markets: []CutMarketName{
			{Country: "MEX", Name: "Chambarete Delantero · Chambarete Trasero"},
			{Country: "USA", Name: "Shin · Shank"},
			{Country: "ARG", Name: "Brazuelo · Garron"},
		},
	},
}

var profiles = map[string]Profile{
	"viva-engorde": {
		State:             "viva",
		Subtype:           "engorde",
		Label:             "Res viva de engorde",
		Description:       "Mayor costo de compra, mejor rendimiento en cortes y salida comercial mas fuerte.",
		SuggestedBuyPrice: 8.40,
		CutsYield:         0.53,
		Components: []ComponentDef{
			{Name: "Menudencias", Ratio: 0.10, Factor: 0.34, FixedPrice: 9.41},
			{Name: "Sangre", Ratio: 0.03, Factor: 0.07},
			{Name: "Cuero", Ratio: 0.08, Factor: 0.24, FixedPrice: 4.73},
			{Name: "Sebo y recortes", Ratio: 0.04, Factor: 0.29},
			{Name: "Huesos", Ratio: 0.15, Factor: 0.18},
			{Name: "Merma", Ratio: 0.07, Factor: 0.00},
		},
	},
	"viva-viajero": {
		State:             "viva",
		Subtype:           "viajero",
		Label:             "Res viva viajera",
		Description:       "Menor costo inicial, salida de carne mas moderada y merma un poco mas alta.",
		SuggestedBuyPrice: 7.55,
		CutsYield:         0.49,
		Components: []ComponentDef{
			{Name: "Menudencias", Ratio: 0.09, Factor: 0.34, FixedPrice: 9.41},
			{Name: "Sangre", Ratio: 0.03, Factor: 0.07},
			{Name: "Cuero", Ratio: 0.08, Factor: 0.24, FixedPrice: 4.73},
			{Name: "Sebo y recortes", Ratio: 0.04, Factor: 0.27},
			{Name: "Huesos", Ratio: 0.17, Factor: 0.18},
			{Name: "Merma", Ratio: 0.10, Factor: 0.00},
		},
	},
	"muerta-engorde": {
		State:             "muerta",
		Subtype:           "engorde",
		Label:             "Res muerta de engorde",
		Description:       "Compra en media res, sin visceras, con mejor aprovechamiento de cortes comerciales.",
		SuggestedBuyPrice: 9.10,
		CutsYield:         0.76,
		Components: []ComponentDef{
			{Name: "Sangre residual", Ratio: 0.01, Factor: 0.04},
			{Name: "Sebo y recortes", Ratio: 0.03, Factor: 0.28},
			{Name: "Huesos", Ratio: 0.18, Factor: 0.18},
			{Name: "Merma", Ratio: 0.02, Factor: 0.00},
		},
	},
	"muerta-viajero": {
		State:             "muerta",
		Subtype:           "viajero",
		Label:             "Res muerta viajera",
		Description:       "Compra en canal con rendimiento correcto, pero con menor salida final de cortes premium.",
		SuggestedBuyPrice: 8.55,
		CutsYield:         0.72,
		Components: []ComponentDef{
			{Name: "Sangre residual", Ratio: 0.01, Factor: 0.04},
			{Name: "Sebo y recortes", Ratio: 0.04, Factor: 0.26},
			{Name: "Huesos", Ratio: 0.20, Factor: 0.18},
			{Name: "Merma", Ratio: 0.03, Factor: 0.00},
		},
	},
}

var tpl Templates

func main() {
	InitDB()
	funcMap := template.FuncMap{
		"money":        formatMoney,
		"kg":           formatKg,
		"percent":      formatPercent,
		"titleState":   titleState,
		"titleSubtype": titleSubtype,
		"mul100":       mul100,
		"mulWeight":    mulWeight,
		"safePercent":  safePercent,
		"marketLabel":  marketLabel,
		"cutName":      marketNamesForCut,
		"cutImage":     cutImage,
	}

	baseDir := "/home/felix/Escritorio/plataforma-ganado-res"
	tpl = Templates{
		home:       template.Must(template.New("home.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "home.html"))),
		selection:  template.Must(template.New("selection.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "selection.html"))),
		calculator: template.Must(template.New("calculator.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "calculator.html"))),
		catalog:    template.Must(template.New("catalog.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "catalog.html"))),
		detail:     template.Must(template.New("detail.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "detail.html"))),
		result:     template.Must(template.New("result.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "result.html"))),
		historial:  template.Must(template.New("historial.html").Funcs(funcMap).ParseFiles(filepath.Join(baseDir, "templates", "historial.html"))),
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(baseDir, "static")))))
	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir(filepath.Join(baseDir, "public")))))
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/seleccion", selectionHandler)
	mux.HandleFunc("/calculadora", calculatorHandler)
	mux.HandleFunc("/catalogo", catalogHandler)
	mux.HandleFunc("/calcular", calculateHandler)
	mux.HandleFunc("/detalle", detailHandler)
	mux.HandleFunc("/exportar", exportHandler)
	mux.HandleFunc("/historial", historialHandler)

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Plataforma lista en http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	renderTemplate(w, tpl.home, HomeData{Today: time.Now().Format("02/01/2006 15:04")})
}

func selectionHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, tpl.selection, SelectionData{
		Options: []SelectionOption{
			{
				State:       "viva",
				Title:       "RES VIVA",
				Description: "COMPRA DESDE EL ORIGEN Y MIDE TODO EL POTENCIAL DEL ANIMAL: PESO, MERMA, SUBPRODUCTOS, CORTES, UTILIDAD Y MARGEN ANTES DE CERRAR EL TRATO.",
				Image:       "/static/images/selection-live-cattle.jpg",
			},
			{
				State:       "muerta",
				Title:       "RES MUERTA",
				Description: "ENTRA CON MEDIA RES Y PROYECTA UNA SALIDA MAS DIRECTA: RENDIMIENTO, CORTES, COSTO REAL Y MARGEN COMERCIAL SIN PERDER TIEMPO.",
				Image:       "/static/images/selection-half-carcass.jpg",
			},
		},
	})
}

func calculatorHandler(w http.ResponseWriter, r *http.Request) {
	state := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("estado")))
	if state != "viva" && state != "muerta" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	renderTemplate(w, tpl.calculator, CalculatorData{
		State:          state,
		StateES:        titleState(state),
		Profiles:       profilesForState(state),
		Cuts:           cutDefs,
		Market:         normalizeMarket(r.URL.Query().Get("mercado")),
		MarketOptions:  availableMarkets(),
		StateNarrative: stateNarrative(state),
	})
}

func catalogHandler(w http.ResponseWriter, r *http.Request) {
	state := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("estado")))
	if state != "viva" && state != "muerta" {
		state = "viva"
	}
	market := normalizeMarket(r.URL.Query().Get("mercado"))
	renderTemplate(w, tpl.catalog, CatalogPageData{
		State:         state,
		StateES:       titleState(state),
		Market:        market,
		MarketLabel:   marketLabel(market),
		MarketOptions: availableMarkets(),
		Cuts:          cutDefs,
	})
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	result, err := parseAndCompute(r)
	if err != nil {
		state := strings.ToLower(strings.TrimSpace(r.FormValue("estado")))
		if state != "viva" && state != "muerta" {
			state = "viva"
		}

		renderTemplate(w, tpl.calculator, CalculatorData{
			State:          state,
			StateES:        titleState(state),
			Profiles:       profilesForState(state),
			Cuts:           cutDefs,
			Market:         normalizeMarket(r.FormValue("mercado")),
			MarketOptions:  availableMarkets(),
			StateNarrative: stateNarrative(state),
			Error:          err.Error(),
		})
		return
	}

	// ✅ SOLO AQUÍ guardas (cuando todo salió bien)
	err = GuardarCalculo(
		result.Profile.State,
		result.PurchaseAmount,
		result.Profit,
	)

	if err != nil {
		log.Println("Error guardando en DB:", err)
	}

	// 👉 mostrar resultado
	renderTemplate(w, tpl.result, ResultPageData{Result: result})
}

func detailHandler(w http.ResponseWriter, r *http.Request) {
	result, err := parseAndCompute(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	renderTemplate(w, tpl.detail, ResultPageData{Result: result})
}

func exportHandler(w http.ResponseWriter, r *http.Request) {
	result, err := parseAndCompute(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	filename := fmt.Sprintf("ganado-%s-%s.xls", result.Profile.State, result.Profile.Subtype)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	_, _ = w.Write([]byte(buildExcelXML(result)))
}

func parseAndCompute(r *http.Request) (Result, error) {
	if err := r.ParseForm(); err != nil {
		return Result{}, fmt.Errorf("no se pudo leer el formulario")
	}

	state := strings.ToLower(strings.TrimSpace(r.FormValue("estado")))
	subtype := strings.ToLower(strings.TrimSpace(r.FormValue("subtipo")))
	market := normalizeMarket(r.FormValue("mercado"))
	profile, ok := profiles[buildProfileKey(state, subtype)]
	if !ok {
		return Result{}, fmt.Errorf("selecciona una categoria valida para la res")
	}

	animals, err := parseIntField(r.FormValue("cantidad"), "Ingresa una cantidad valida de reses")
	if err != nil {
		return Result{}, err
	}
	weight, err := parseFloatField(r.FormValue("peso"), "Ingresa un peso mayor a cero")
	if err != nil {
		return Result{}, err
	}
	buyPrice, err := parseFloatField(r.FormValue("precio_compra"), "Ingresa un precio de compra valido")
	if err != nil {
		return Result{}, err
	}
	salePrice, err := parseFloatField(r.FormValue("precio_venta"), "Ingresa un precio de venta valido")
	if err != nil {
		return Result{}, err
	}
	operatingCost, err := parseFloatField(r.FormValue("costo_operativo"), "Ingresa un costo operativo valido")
	if err != nil {
		return Result{}, err
	}

	return compute(profile, market, animals, weight, buyPrice, salePrice, operatingCost), nil
}

func compute(profile Profile, market string, animals int, inputWeightKg, buyPrice, salePrice, operatingCost float64) Result {
	totalInputWeight := float64(animals) * inputWeightKg
	purchaseAmount := totalInputWeight * buyPrice
	cutsWeight := totalInputWeight * profile.CutsYield

	components := make([]CalculatedComponent, 0, len(profile.Components))
	cuts := make([]CalculatedCut, 0, len(cutDefs))
	estimatedRevenue := 0.0
	byproductWeight := 0.0
	wasteWeight := 0.0

	for _, component := range profile.Components {
		displayRatio := component.Ratio
		weightKg := totalInputWeight * component.Ratio
		displayWeight := weightKg
		unitPrice := salePrice * component.Factor
		if component.FixedPrice > 0 {
			unitPrice = component.FixedPrice
		}
		if isWaste(component.Name) {
			displayRatio = component.Ratio * 2
			displayWeight = weightKg * 2
			unitPrice = buyPrice
		}
		amount := weightKg * unitPrice
		if isWaste(component.Name) {
			amount = displayWeight * unitPrice
		}
		components = append(components, CalculatedComponent{
			Name:      component.Name,
			Ratio:     displayRatio,
			WeightKg:  displayWeight,
			UnitPrice: unitPrice,
			Amount:    amount,
		})
		estimatedRevenue += amount
		if isWaste(component.Name) {
			wasteWeight += displayWeight
		} else {
			byproductWeight += displayWeight
		}
	}

	for _, cut := range cutDefs {
		weightKg := cutsWeight * cut.Ratio
		unitPrice := salePrice * cut.Factor
		amount := weightKg * unitPrice
		displayName := marketNamesForCut(cut, market)
		cuts = append(cuts, CalculatedCut{
			GroupName: cut.Name,
			Name:      displayName,
			Market:    market,
			Ratio:     cut.Ratio,
			WeightKg:  weightKg,
			UnitPrice: unitPrice,
			Amount:    amount,
		})
		estimatedRevenue += amount
	}

	totalCost := purchaseAmount + operatingCost
	profit := estimatedRevenue - totalCost
	marginPercent := 0.0
	if totalCost > 0 {
		marginPercent = (profit / totalCost) * 100
	}

	q := url.Values{}
	q.Set("estado", profile.State)
	q.Set("subtipo", profile.Subtype)
	q.Set("cantidad", strconv.Itoa(animals))
	q.Set("peso", fmt.Sprintf("%.2f", inputWeightKg))
	q.Set("precio_compra", fmt.Sprintf("%.2f", buyPrice))
	q.Set("precio_venta", fmt.Sprintf("%.2f", salePrice))
	q.Set("costo_operativo", fmt.Sprintf("%.2f", operatingCost))
	q.Set("mercado", market)

	return Result{
		Profile:            profile,
		Market:             market,
		MarketLabel:        marketLabel(market),
		AnimalCount:        animals,
		InputWeightKg:      inputWeightKg,
		BuyPricePerKg:      buyPrice,
		BaseSalePricePerKg: salePrice,
		OperatingCost:      operatingCost,
		Components:         components,
		Cuts:               cuts,
		TotalCutsWeightKg:  cutsWeight,
		TotalByproductKg:   byproductWeight,
		TotalWasteKg:       wasteWeight,
		PurchaseAmount:     purchaseAmount,
		InventoryOutputKg:  cutsWeight + byproductWeight,
		EstimatedRevenue:   estimatedRevenue,
		Profit:             profit,
		MarginPercent:      marginPercent,
		LossPercent:        safePercent(wasteWeight, totalInputWeight),
		ExportQuery:        q.Encode(),
		ExportURL:          "/exportar?" + q.Encode(),
		DetailURL:          "/detalle?" + q.Encode(),
		GeneratedAt:        time.Now().Format("02/01/2006 15:04"),
	}
}

func buildExcelXML(result Result) string {
	var b bytes.Buffer
	b.WriteString("<?xml version=\"1.0\"?>\n")
	b.WriteString("<?mso-application progid=\"Excel.Sheet\"?>\n")
	b.WriteString("<Workbook xmlns=\"urn:schemas-microsoft-com:office:spreadsheet\" xmlns:ss=\"urn:schemas-microsoft-com:office:spreadsheet\">")
	b.WriteString("<Worksheet ss:Name=\"Resumen\"><Table>")
	writeExcelRow(&b, "Plataforma de Ganado de Res")
	writeExcelRow(&b, "Fecha de calculo", result.GeneratedAt)
	writeExcelRow(&b, "Perfil", result.Profile.Label)
	writeExcelRow(&b, "Mercado de referencia", result.MarketLabel)
	writeExcelRow(&b, "Cantidad de reses", strconv.Itoa(result.AnimalCount))
	writeExcelRow(&b, "Peso por res (kg)", fmt.Sprintf("%.2f", result.InputWeightKg))
	writeExcelRow(&b, "Peso total de entrada (kg)", fmt.Sprintf("%.2f", mulWeight(result.InputWeightKg, result.AnimalCount)))
	writeExcelRow(&b, "Precio de compra por kg", fmt.Sprintf("%.2f", result.BuyPricePerKg))
	writeExcelRow(&b, "Precio base de venta por kg", fmt.Sprintf("%.2f", result.BaseSalePricePerKg))
	writeExcelRow(&b, "Costo operativo", fmt.Sprintf("%.2f", result.OperatingCost))
	writeExcelRow(&b, "Ingreso estimado", fmt.Sprintf("%.2f", result.EstimatedRevenue))
	writeExcelRow(&b, "Costo de compra", fmt.Sprintf("%.2f", result.PurchaseAmount))
	writeExcelRow(&b, "Utilidad", fmt.Sprintf("%.2f", result.Profit))
	writeExcelRow(&b, "Margen (%)", fmt.Sprintf("%.2f", result.MarginPercent))
	writeExcelRow(&b, "Merma (%)", fmt.Sprintf("%.2f", result.LossPercent))
	writeExcelRow(&b, "Inventario de salida (kg)", fmt.Sprintf("%.2f", result.InventoryOutputKg))
	b.WriteString("</Table></Worksheet>")

	b.WriteString("<Worksheet ss:Name=\"Componentes\"><Table>")
	writeExcelRow(&b, "Componente", "Participacion", "Peso kg", "Precio por kg", "Importe")
	for _, component := range result.Components {
		writeExcelRow(&b, component.Name, fmt.Sprintf("%.2f%%", component.Ratio*100), fmt.Sprintf("%.2f", component.WeightKg), fmt.Sprintf("%.2f", component.UnitPrice), fmt.Sprintf("%.2f", component.Amount))
	}
	b.WriteString("</Table></Worksheet>")

	b.WriteString("<Worksheet ss:Name=\"Cortes\"><Table>")
	writeExcelRow(&b, "Grupo", "Corte segun mercado", "Participacion", "Peso kg", "Precio por kg", "Importe")
	for _, cut := range result.Cuts {
		writeExcelRow(&b, cut.GroupName, cut.Name, fmt.Sprintf("%.2f%%", cut.Ratio*100), fmt.Sprintf("%.2f", cut.WeightKg), fmt.Sprintf("%.2f", cut.UnitPrice), fmt.Sprintf("%.2f", cut.Amount))
	}
	b.WriteString("</Table></Worksheet></Workbook>")
	return b.String()
}

func writeExcelRow(b *bytes.Buffer, cells ...string) {
	b.WriteString("<Row>")
	for _, cell := range cells {
		b.WriteString("<Cell><Data ss:Type=\"String\">")
		b.WriteString(template.HTMLEscapeString(cell))
		b.WriteString("</Data></Cell>")
	}
	b.WriteString("</Row>")
}

func parseFloatField(raw string, message string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf(message)
	}
	return value, nil
}

func parseIntField(raw string, message string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf(message)
	}
	return value, nil
}

func profilesForState(state string) []Profile {
	list := make([]Profile, 0, 2)
	for _, key := range []string{buildProfileKey(state, "engorde"), buildProfileKey(state, "viajero")} {
		list = append(list, profiles[key])
	}
	return list
}

func buildProfileKey(state, subtype string) string {
	return state + "-" + subtype
}

func availableMarkets() []string {
	return []string{"mex", "usa", "arg", "bra"}
}

func normalizeMarket(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	for _, market := range availableMarkets() {
		if value == market {
			return value
		}
	}
	return "mex"
}

func marketLabel(market string) string {
	switch normalizeMarket(market) {
	case "usa":
		return "USA"
	case "arg":
		return "ARG"
	case "bra":
		return "BRA"
	default:
		return "MEX"
	}
}

func marketNamesForCut(cut CutDef, market string) string {
	normalized := normalizeMarket(market)
	fallback := cut.Name
	for _, item := range cut.Markets {
		if strings.ToLower(item.Country) == normalized {
			return item.Name
		}
		if strings.ToLower(item.Country) == "mex" {
			fallback = item.Name
		}
	}
	return fallback
}

func cutImage(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "lomo":
		return "/public/images/producto1.jpg"
	case "costillar":
		return "/public/images/producto3.jpg"
	case "aguayon":
		return "/public/images/producto2.jpg"
	case "espaldilla":
		return "/public/images/producto5.jpg"
	case "pecho":
		return "/public/images/producto4.jpg"
	case "pierna":
		return "/public/images/producto5.jpg"
	case "chambarete":
		return "/public/images/producto3.jpg"
	default:
		return "/public/images/producto2.jpg"
	}
}

func stateNarrative(state string) string {
	if state == "muerta" {
		return "Estas optando por res muerta (media res), una alternativa mas directa y eficiente para tu operacion. En este modelo, la merma se reduce al eliminar factores como el cuero y otras partes no comercializables, lo que impacta directamente en tus costos. Aqui el enfoque es claro: entender las diferencias de precio y estructura para proyectar correctamente tus margenes y tomar decisiones mas inteligentes en tu negocio."
	}
	return "Estas eligiendo trabajar con res viva, una decision estrategica que te abre la puerta a una gestion completa y detallada de todo el proceso. Aqui no solo compras ganado, obtienes control total: podras visualizar con precision la merma, calcular utilidades reales, analizar margenes y porcentajes, todo adaptado a tu moneda. Es el nivel donde cada dato se convierte en una ventaja para maximizar tu rentabilidad."
}

func formatMoney(v float64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = math.Abs(v)
	}
	whole := int64(v)
	cents := int(math.Round((v - float64(whole)) * 100))
	if cents == 100 {
		whole++
		cents = 0
	}
	return fmt.Sprintf("%sS/ %s.%02d", sign, formatThousands(whole), cents)
}

func formatKg(v float64) string {
	return fmt.Sprintf("%s kg", formatNumber(v))
}

func formatPercent(v float64) string {
	return fmt.Sprintf("%s%%", formatNumber(v))
}

func formatNumber(v float64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = math.Abs(v)
	}
	whole := int64(v)
	decimals := int(math.Round((v - float64(whole)) * 100))
	if decimals == 100 {
		whole++
		decimals = 0
	}
	return fmt.Sprintf("%s%s,%02d", sign, formatThousands(whole), decimals)
}

func formatThousands(v int64) string {
	s := strconv.FormatInt(v, 10)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	pre := len(s) % 3
	if pre > 0 {
		out = append(out, s[:pre]...)
		if len(s) > pre {
			out = append(out, '.')
		}
	}
	for i := pre; i < len(s); i += 3 {
		out = append(out, s[i:i+3]...)
		if i+3 < len(s) {
			out = append(out, '.')
		}
	}
	return string(out)
}

func titleState(state string) string {
	if state == "muerta" {
		return "Res muerta"
	}
	return "Res viva"
}

func titleSubtype(subtype string) string {
	if subtype == "engorde" {
		return "Engorde"
	}
	return "Viajero"
}

func mul100(v float64) float64 {
	return v * 100
}

func mulWeight(weight float64, count int) float64 {
	return weight * float64(count)
}

func isWaste(name string) bool {
	return strings.Contains(strings.ToLower(name), "merma")
}

func safePercent(a, total float64) float64 {
	if total == 0 {
		return 0
	}
	return (a / total) * 100
}

func renderTemplate(w http.ResponseWriter, tpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(w, data); err != nil {
		http.Error(w, "no se pudo renderizar la vista", http.StatusInternalServerError)
	}
}

func historialHandler(w http.ResponseWriter, r *http.Request) {
	calculos, err := ObtenerCalculos()
	if err != nil {
		http.Error(w, "Error obteniendo datos", http.StatusInternalServerError)
		return
	}

	renderTemplate(w, tpl.historial, calculos)
}
