const defaults = {
  purchasePriceByType: {
    engorde: 6.4,
    viajero: 5.55,
    muerto: 6.05,
  },
  yieldByType: {
    engorde: 0.58,
    viajero: 0.54,
    muerto: 0.72,
  },
  shrinkByType: {
    engorde: 0.42,
    viajero: 0.46,
    muerto: 0.28,
  },
  cutsDistribution: [
    { name: "Lomo fino", ratio: 0.055 },
    { name: "Lomo ancho", ratio: 0.092 },
    { name: "Costilla", ratio: 0.16 },
    { name: "Pierna", ratio: 0.19 },
    { name: "Paleta", ratio: 0.14 },
    { name: "Pecho", ratio: 0.11 },
    { name: "Falalda y recorte", ratio: 0.13 },
    { name: "Molida y proceso", ratio: 0.123 },
  ],
};

const form = document.getElementById("cattleForm");
const entryType = document.getElementById("entryType");
const liveSubtype = document.getElementById("liveSubtype");
const subtypeField = document.getElementById("subtypeField");
const pricePerKg = document.getElementById("pricePerKg");
const weightInput = document.getElementById("weight");
const salePricePerKg = document.getElementById("salePricePerKg");
const operatingCost = document.getElementById("operatingCost");
const formView = document.getElementById("formView");
const resultsView = document.getElementById("resultsView");
const summaryGrid = document.getElementById("summaryGrid");
const analysisGrid = document.getElementById("analysisGrid");
const cutsTableWrapper = document.getElementById("cutsTableWrapper");
const backButton = document.getElementById("backButton");

const numberFormat = new Intl.NumberFormat("es-PE", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const currencyFormat = new Intl.NumberFormat("es-PE", {
  style: "currency",
  currency: "USD",
  minimumFractionDigits: 2,
});

function resolveCategory() {
  if (entryType.value === "muerto") {
    return "muerto";
  }
  return liveSubtype.value || "";
}

function applySuggestedPrice() {
  const category = resolveCategory();
  if (!category || !defaults.purchasePriceByType[category]) {
    pricePerKg.value = "";
    return;
  }
  pricePerKg.value = defaults.purchasePriceByType[category];
}

function syncFormVisibility() {
  const isLive = entryType.value === "vivo";
  subtypeField.classList.toggle("hidden", !isLive);
  liveSubtype.required = isLive;
  if (!isLive) {
    liveSubtype.value = "";
  }
  applySuggestedPrice();
}

function buildCutsTable(cuts) {
  const rows = cuts
    .map(
      (cut) => `
        <tr>
          <td>${cut.name}</td>
          <td>${numberFormat.format(cut.percent * 100)}%</td>
          <td>${numberFormat.format(cut.weight)} kg</td>
        </tr>
      `,
    )
    .join("");

  return `
    <table>
      <thead>
        <tr>
          <th>Corte</th>
          <th>Participacion</th>
          <th>Peso estimado</th>
        </tr>
      </thead>
      <tbody>${rows}</tbody>
    </table>
  `;
}

function renderCards(container, items, type) {
  container.innerHTML = items
    .map((item) => {
      const className = type === "analysis" ? "analysis-item" : "summary-item";
      const valueClass = item.tone ? ` ${item.tone}` : "";
      return `
        <article class="${className}">
          <span>${item.label}</span>
          <strong class="${valueClass.trim()}">${item.value}</strong>
        </article>
      `;
    })
    .join("");
}

function computeProjection(data) {
  const yieldRate = defaults.yieldByType[data.category];
  const shrinkRate = defaults.shrinkByType[data.category];
  const usableWeight = data.weight * yieldRate;
  const shrinkKg = data.weight - usableWeight;
  const purchaseCost = data.weight * data.purchasePricePerKg;
  const totalCost = purchaseCost + data.operatingCost;
  const estimatedRevenue = usableWeight * data.salePricePerKg;
  const profit = estimatedRevenue - totalCost;
  const margin = totalCost > 0 ? (profit / totalCost) * 100 : 0;

  const cuts = defaults.cutsDistribution.map((cut) => ({
    name: cut.name,
    percent: cut.ratio,
    weight: usableWeight * cut.ratio,
  }));

  return {
    ...data,
    yieldRate,
    shrinkRate,
    usableWeight,
    shrinkKg,
    purchaseCost,
    totalCost,
    estimatedRevenue,
    profit,
    margin,
    cuts,
  };
}

function showResults(projection) {
  const typeLabel =
    projection.entryType === "muerto"
      ? "Ganado muerto"
      : projection.category === "engorde"
        ? "Ganado vivo - engorde"
        : "Ganado vivo - viajero";

  renderCards(summaryGrid, [
    { label: "Ingreso", value: typeLabel },
    { label: "Peso inicial", value: `${numberFormat.format(projection.weight)} kg` },
    { label: "Peso util estimado", value: `${numberFormat.format(projection.usableWeight)} kg` },
    {
      label: "Utilidad proyectada",
      value: currencyFormat.format(projection.profit),
      tone: projection.profit >= 0 ? "profit-positive" : "profit-negative",
    },
  ]);

  renderCards(
    analysisGrid,
    [
      {
        label: "Merma",
        value: `${numberFormat.format(projection.shrinkKg)} kg`,
      },
      {
        label: "Merma porcentual",
        value: `${numberFormat.format(projection.shrinkRate * 100)}%`,
      },
      {
        label: "Costo total",
        value: currencyFormat.format(projection.totalCost),
      },
      {
        label: "Venta estimada",
        value: currencyFormat.format(projection.estimatedRevenue),
      },
      {
        label: "Costo compra",
        value: currencyFormat.format(projection.purchaseCost),
      },
      {
        label: "Precio compra/kg",
        value: currencyFormat.format(projection.purchasePricePerKg),
      },
      {
        label: "Precio venta/kg util",
        value: currencyFormat.format(projection.salePricePerKg),
      },
      {
        label: "Margen",
        value: `${numberFormat.format(projection.margin)}%`,
        tone: projection.margin >= 0 ? "profit-positive" : "profit-negative",
      },
    ],
    "analysis",
  );

  cutsTableWrapper.innerHTML = buildCutsTable(projection.cuts);
  formView.classList.add("hidden");
  resultsView.classList.remove("hidden");
  resultsView.classList.add("active");
}

entryType.addEventListener("change", syncFormVisibility);
liveSubtype.addEventListener("change", applySuggestedPrice);

form.addEventListener("submit", (event) => {
  event.preventDefault();

  const category = resolveCategory();
  const weight = Number(weightInput.value);
  const purchasePricePerKg = Number(pricePerKg.value);
  const saleValue = Number(salePricePerKg.value);
  const operatingValue = Number(operatingCost.value);

  if (!category) {
    window.alert("Selecciona el tipo de ganado antes de procesar.");
    return;
  }

  if ([weight, purchasePricePerKg, saleValue, operatingValue].some((value) => value <= 0)) {
    window.alert("Ingresa valores numericos mayores a cero.");
    return;
  }

  const projection = computeProjection({
    entryType: entryType.value,
    category,
    weight,
    purchasePricePerKg,
    salePricePerKg: saleValue,
    operatingCost: operatingValue,
  });

  showResults(projection);
});

backButton.addEventListener("click", () => {
  resultsView.classList.add("hidden");
  formView.classList.remove("hidden");
  formView.classList.add("active");
});

syncFormVisibility();
