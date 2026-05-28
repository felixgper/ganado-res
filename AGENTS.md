# AGENTS.md

## 1. PROJECT OVERVIEW

This project is a Go-based web application designed to analyze **profitability in cattle trading (Peru market)**.

The system allows users to:

* Simulate cattle purchases
* Calculate yield (cuts and byproducts)
* Evaluate profitability (utility and margin)

The application is **business-critical**: accuracy and consistency of calculations are a top priority.

---

## 2. TECH STACK & ARCHITECTURE

* Backend: Go (single entry point: `main.go`)
* Rendering: Server-side HTML templates (`templates/`)
* Static assets: CSS and images (`static/`)
* No frontend framework (minimal JavaScript)

### Structure:

* `main.go` → routing, business logic, calculations
* `templates/` → UI views
* `static/` → styles and assets
* Legacy files (`index.html`, `styles.css`, `script.js`) → avoid modifying

---

## 3. CORE BUSINESS RULES (CRITICAL)

All calculation logic depends on:

* `profiles` → defines yield behavior
* `cutDefs` → defines cuts and percentages

### Rules:

* DO NOT modify percentages or logic without explicit reasoning
* DO NOT introduce inconsistencies in totals (must always balance)
* Any change here requires validation across all flows

---

## 4. FUNCTIONAL REQUIREMENTS

The system must support:

### Purchase Types:

* RES VIVA (live cattle)
* RES MUERTA (processed meat)

### Output Requirements:

* Meat cuts distribution
* Byproducts
* Yield percentages
* Total revenue
* Profit (utility)
* Margin (%)

---

## 5. EXPORT FEATURE

Endpoint: `/exportar`

Requirements:

* Must generate a valid Excel file
* File must download correctly
* Data must match on-screen calculations exactly

---

## 6. UI / UX RULES (MANDATORY)

* ALL TEXT MUST BE IN UPPERCASE
* FONT: ARIAL BLACK
* COLOR THEME: GREEN (CATTLE INDUSTRY)
* STYLE: SALES-ORIENTED (IMPACTFUL LANGUAGE)

The UI must feel like a **decision-making tool for traders**, not a generic calculator.

---

## 7. DEVELOPMENT CONSTRAINTS

* DO NOT break existing functionality
* DO NOT change project structure
* PRIORITIZE backend (Go) over frontend
* APPLY minimal and controlled changes
* ALWAYS preserve compatibility with existing templates

---

## 8. CODING STANDARDS

* Use `gofmt` formatting

* Use clear PascalCase naming:

  * `CalculatorData`
  * `CalculatedCut`

* Keep form/query fields in lowercase:

  * `estado`
  * `subtipo`
  * `precio_compra`

---

## 9. VALIDATION CHECKLIST (MANDATORY)

Before completing any task:

* `go build ./...` passes without errors

* Manual testing:

  * `/`
  * `/seleccion`
  * `/calculadora?estado=viva`
  * `/calculadora?estado=muerta`

* UI follows uppercase and style rules

* Calculations remain consistent

* Export feature works correctly

---

## 10. AGENT BEHAVIOR RULES (CRITICAL)

When acting on this repository, the agent MUST:

1. Analyze existing code before making changes
2. Explain proposed changes clearly BEFORE applying them
3. Apply minimal modifications only
4. Avoid rewriting working logic unnecessarily
5. Validate impact on:

   * calculations
   * templates
   * export functionality

---

## 11. PROMPT ALIGNMENT STRATEGY

All tasks must align with these principles:

* Respect business rules
* Respect project structure
* Maintain consistency in UI and data
* Avoid assumptions without verification

---

## 12. FUTURE EXTENSIONS (GUIDELINE)

Potential expansions:

* Multi-species support (pollo, cerdo)
* Dynamic pricing inputs
* Inventory integration
* Reporting dashboards

All extensions must preserve the current architecture simplicity and reliability.

---
  