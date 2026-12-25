package mcp

const (
	ToolResolveCustomer     = "resolve_customer"
	ToolResolveWarehouse    = "resolve_warehouse"
	ToolResolveProduct      = "resolve_product"
	ToolResolveMaterial     = "resolve_material"
	ToolProductDetails      = "product_details"
	ToolSalesReport         = "sales_report"
	ToolStockBalance        = "stock_balance"
	ToolStockTurnover       = "stock_turnover"
	ToolAvailabilityReport  = "availability_report"
	ToolTopProducts         = "top_products"
	ToolCustomerSummary     = "customer_summary"
	ToolResolveSalesChannel = "resolve_sales_channel"
	ToolResolveFirm         = "resolve_firm"
	ToolResolveCash         = "resolve_cash"
	ToolResolveCostArticle  = "resolve_cost_article"
	ToolResolveOperation    = "resolve_operation"
	ToolCashBalance         = "cash_balance"
	ToolCashFlow            = "cash_flow"
	ToolReceivablesBalance  = "receivables_balance"
	ToolPayablesBalance     = "payables_balance"
	ToolPurchasesReport     = "purchases_report"
	ToolGoodsInTransit      = "goods_in_transit"
	ToolStockReserves       = "stock_reserves"
	ToolReturnsReport       = "returns_report"
	ToolEventLog            = "event_log"
	ToolObjectHistory       = "object_history"
	ToolFindDocument        = "find_document"
	ToolDocumentCard        = "document_card"
	ToolRegisterRecords     = "register_records"
	ToolCatalogItem         = "catalog_item"
	ToolJobsStatus          = "jobs_status"
	ToolQuery               = "query"

	// Производственный блок: спецификации (нормы расхода) и документы Производство.
	ToolProductSpecification     = "product_specification"
	ToolSpecificationCost        = "specification_cost"
	ToolSpecificationExplode     = "specification_explode"
	ToolSpecificationWhereUsed   = "specification_where_used"
	ToolSpecificationVersions    = "specification_versions"
	ToolSpecificationList        = "specification_list"
	ToolProductionOutput         = "production_output"
	ToolProductionConsumption    = "production_consumption"
	ToolProductionDocumentDetail = "production_document"

	// Прайсы: типы цен и цены номенклатуры.
	ToolResolvePriceType = "resolve_price_type"
	ToolPriceList        = "price_list"
	ToolPriceHistory     = "price_history"
)

// AllToolScopes — все права, которыми закрыты инструменты, в порядке первого появления
// в списке инструментов. Источник истины — ToolScopes: добавил инструмент с новым правом,
// и право автоматически попало сюда.
func AllToolScopes() []string {
	seen := make(map[string]bool, len(ToolScopes))
	out := make([]string, 0, len(ToolScopes))

	for _, tool := range GetTools() {
		scope, ok := ToolScopes[tool.Name]
		if !ok || scope == "" || seen[scope] {
			continue
		}
		seen[scope] = true
		out = append(out, scope)
	}

	// Право на себестоимость закрывает ещё и отдельные меры sales_report, а не только
	// инструменты целиком — если ни один инструмент его не требует, оно всё равно нужно.
	if !seen[ScopeReportCost] {
		out = append(out, ScopeReportCost)
	}

	return out
}

// EnsureToolScopes — дописывает к списку scope те права инструментов, которых в нём нет.
//
// Scope, объявленный в коде и забытый в конфиге, исчезает молча: metadata его не анонсирует,
// DCR-регистрация вырезает (intersectScopes), токен его не получает, инструмент пропадает
// из tools/list — и ни одной ошибки нигде. Именно так mcp:admin:data не доехал до прода.
//
// Доступ это не раздаёт: право лишь становится ЗАПРАШИВАЕМЫМ. Кому оно достанется, решает
// 1С — scopes аккаунта (MCP.AccountScopes), с которыми пересекается запрос в authorize.
// Порядок исходного списка сохраняется: он виден в metadata и читается людьми.
func EnsureToolScopes(list []string) []string {
	have := make(map[string]bool, len(list))
	out := make([]string, 0, len(list)+4)

	for _, scope := range list {
		if scope == "" || have[scope] {
			continue
		}
		have[scope] = true
		out = append(out, scope)
	}

	for _, scope := range AllToolScopes() {
		if !have[scope] {
			have[scope] = true
			out = append(out, scope)
		}
	}

	return out
}

// ScopeReportCost — доступ к себестоимости. Исторически это measure-level право (меры
// cost/profit/margin внутри sales_report), поэтому оно проверяется отдельно от ToolScopes
// при фильтрации схемы в handleToolsList. Начиная с производственного блока это ещё и
// tool-level scope: нормы расхода сырья и себестоимость выпуска — та же чувствительная
// информация, что и закупочные цены, поэтому производственные инструменты закрыты им же
// (см. ToolScopes ниже). Финально право проверяется на стороне 1С по заголовку
// X-MCP-Scopes (defense in depth).
const ScopeReportCost = "mcp:report:cost"

// ScopeAdminData — чтение первички базы: реквизиты документов и справочников, записи
// регистров, состояние регламентных заданий. Должен быть в supported_scopes конфига гейта,
// иначе инструменты срежутся при DCR-регистрации до выпуска токена.
const ScopeAdminData = "mcp:admin:data"

// ScopeAdminQuery — произвольный запрос на языке запросов 1С. В ScopeAdminData не входит:
// запрос читает любую таблицу базы, а не одну карточку или регистр по отбору.
const ScopeAdminQuery = "mcp:admin:query"

// QueryMaxLimit — потолок limit у query, тот же, что проверяет 1С.
const QueryMaxLimit = 10000

// ScopeReportPrices — типы цен и цены номенклатуры (resolve_price_type, price_list). Закупочные
// и себестоимостные типы цен внутри этих инструментов дополнительно закрыты ScopeReportCost —
// это решает 1С по категории типа цен и заголовку X-MCP-Scopes, гейт тип цены не знает.
const ScopeReportPrices = "mcp:report:prices"

// CostMeasures — меры, закрытые правом ScopeReportCost, по инструментам. Должны быть синхронны
// с белыми списками мер в CommonModules/MCP (BSL) и со значениями enum в схемах ниже.
//
// Ключ — инструмент, а не просто имя меры: имя `amount` само по себе о чувствительности ничего
// не говорит. В sales_report это выручка, в purchases_report — закупочные обороты, открытые
// money-правом. Закрывать нужно ровно те меры, за которыми стоит СЕБЕСТОИМОСТЬ, а это свойство
// пары «инструмент + мера», а не имени.
var CostMeasures = map[string][]string{
	ToolSalesReport: {"cost", "profit", "margin"},
	// stock_balance.amount — СуммаBalance регистра остатков, то есть себестоимость партий
	// (ЦенаПартии × Количество): amount/qty даёт закупочную цену за единицу.
	ToolStockBalance: {"amount"},
	// Обороты того же регистра: суммы движений — та же себестоимость партий.
	ToolStockTurnover: {"amount_in", "amount_out", "amount_net"},
	// Товары в пути: обе суммы — стоимость поставки от поставщика, та же закупочная цена.
	// Без этого её читали бы отсюда в обход закрытого stock_balance.amount.
	ToolGoodsInTransit: {"amount", "amount_in_currency"},
}

// PriceMeasures — меры, закрытые правом ScopeReportPrices: list_amount / qty — это цена прайса.
var PriceMeasures = map[string][]string{
	ToolSalesReport: {"list_amount", "discount_amount", "discount_pct"},
}

// facetNotes — что сказать модели о грани, добавленной профилем базы (extra). Профиль
// передаёт только имена: смысл грани гейт знает, а 1С в health его не описывает.
type facetNotes struct {
	// Filters — описание свойства отбора целиком.
	Filters map[string]string
	// GroupBy — предложение, дописываемое к описанию group_by, если значение добавлено.
	GroupBy map[string]string
}

// extraFacetNotes — описания граней extra по инструментам. Грань без записи здесь всё равно
// добавляется, просто с общим описанием.
var extraFacetNotes = map[string]facetNotes{
	// Связь возврата с продажей (УПП): заказ из шапки возврата и документ продажи из его строк.
	ToolReturnsReport: {
		Filters: map[string]string{
			"order_ids": "Filter by customer order IDs (the order the return was entered against). " +
				"Take the id from find_document or from the order dimension of this report.",
			"sale_document_ids": "Filter by sale document IDs (the sale the returned goods came from). " +
				"Take the id from find_document (e.g. doc_type РеализацияТоваровУслуг) or from the " +
				"sale_document dimension. Returns are selected by THEIR date: to answer 'were there " +
				"returns for this sale', the period must cover the return dates, not the sale date.",
		},
		GroupBy: map[string]string{
			"order": "order = the customer order the return was entered against; the only link to " +
				"the sale for returns not based on a sale document.",
			"sale_document": "sale_document = the sale the returned goods came from; filled only for " +
				"returns entered on the basis of a sale document. Returns against an order (web " +
				"orders), manual returns and retail returns in the same shift show '(не указано)' — " +
				"for them use order.",
		},
	},
}

// ToolScopes — обязательный scope для каждого MCP-инструмента.
// Проверяется в handleToolsCall и используется для фильтрации tools/list по правам пользователя.
// При добавлении нового инструмента — обязательно прописать его сюда, иначе вызов будет отказан.
var ToolScopes = map[string]string{
	ToolResolveCustomer:    "mcp:resolve",
	ToolResolveWarehouse:   "mcp:resolve",
	ToolResolveProduct:     "mcp:resolve",
	ToolProductDetails:     "mcp:resolve",
	ToolSalesReport:        "mcp:report:sales",
	ToolStockBalance:       "mcp:report:stock",
	ToolStockTurnover:      "mcp:report:stock",
	ToolAvailabilityReport: "mcp:report:stock",
	// Товары в пути — те же остатки, только в отдельном регистре: право как у stock_balance.
	ToolGoodsInTransit: "mcp:report:stock",
	// Резервы — та же складская величина (мера reserved_qty у stock_balance), только в разрезе
	// клиента и документа. Имя контрагента раскрывает и goods_in_transit разрезом supplier,
	// поэтому отдельного права не заводим.
	ToolStockReserves:   "mcp:report:stock",
	ToolTopProducts:     "mcp:report:sales",
	ToolCustomerSummary: "mcp:report:sales",
	// Возвраты — оборотная сторона продаж: те же клиенты, товары и суммы выручки.
	ToolReturnsReport:       "mcp:report:sales",
	ToolResolveSalesChannel: "mcp:resolve",
	// Фирма (юрлицо) — измерение отчётов, а не чувствительные данные сама по себе:
	// общий mcp:resolve. В многофирменных базах видимый список дополнительно урезается
	// правами учётной записи на стороне 1С.
	ToolResolveFirm: "mcp:resolve",
	// Кассы / виды операций / статьи затрат используются ТОЛЬКО денежными отчётами, поэтому их
	// резолверы закрыты тем же scope mcp:report:money — иначе пользователь без доступа к деньгам
	// видел бы резолверы, ссылающиеся в описании на недоступные cash_flow/cash_balance, и мог бы
	// решить, что отчёт «есть, но спрятан». Скрываем резолверы вместе с отчётами.
	ToolResolveCash:        "mcp:report:money",
	ToolResolveCostArticle: "mcp:report:money",
	ToolResolveOperation:   "mcp:report:money",
	ToolCashBalance:        "mcp:report:money",
	ToolCashFlow:           "mcp:report:money",
	// Взаиморасчёты (ДЗ/КЗ) — та же чувствительность, что денежные отчёты: один scope mcp:report:money.
	ToolReceivablesBalance: "mcp:report:money",
	ToolPayablesBalance:    "mcp:report:money",
	// Закупки раскрывают суммы по поставщикам — закрываем тем же money-правом (CCC-связка целиком).
	ToolPurchasesReport: "mcp:report:money",
	// Админ-инструменты: чтение журнала регистрации и резолв документов для аудита.
	// Журнал содержит PII — отдельное чувствительное право, выдаётся только доверенным аккаунтам.
	ToolEventLog:      "mcp:admin:eventlog",
	ToolObjectHistory: "mcp:admin:eventlog",
	ToolFindDocument:  "mcp:admin:eventlog",
	// Чтение первички: реквизиты документов и справочников, записи регистров, состояние
	// регламентных заданий. Отдельное право от журнала: журнал нужен, чтобы разобрать
	// ДЕЙСТВИЯ людей, а карточки и регистры — чтобы разобрать УЧЁТНЫЙ случай. Это разные
	// задачи и, как правило, разные люди. Финально право проверяется в 1С по X-MCP-Scopes.
	ToolDocumentCard:    ScopeAdminData,
	ToolRegisterRecords: ScopeAdminData,
	ToolCatalogItem:     ScopeAdminData,
	ToolJobsStatus:      ScopeAdminData,
	ToolQuery:           ScopeAdminQuery,
	// Производственный блок целиком закрыт правом на себестоимость: спецификация раскрывает
	// рецептуру продукта, а отчёты по выпуску — стоимость сырья в каждом изделии.
	// resolve_material — часть того же контура: названия сырья спецификации и так раскрывают,
	// но общий mcp:resolve производственную номенклатуру видеть не должен.
	ToolResolveMaterial:          ScopeReportCost,
	ToolProductSpecification:     ScopeReportCost,
	ToolSpecificationCost:        ScopeReportCost,
	ToolSpecificationExplode:     ScopeReportCost,
	ToolSpecificationWhereUsed:   ScopeReportCost,
	ToolSpecificationVersions:    ScopeReportCost,
	ToolSpecificationList:        ScopeReportCost,
	ToolProductionOutput:         ScopeReportCost,
	ToolProductionConsumption:    ScopeReportCost,
	ToolProductionDocumentDetail: ScopeReportCost,
	// Прайсы — своё право: оптовые и розничные цены нужны тем, кому себестоимость не положена.
	ToolResolvePriceType: ScopeReportPrices,
	ToolPriceList:        ScopeReportPrices,
	ToolPriceHistory:     ScopeReportPrices,
}

func GetTools() []Tool {
	return []Tool{
		{
			Name:        ToolResolveCustomer,
			Description: "Search customers by name, phone, or other identifying information. Returns a list of matching candidates for disambiguation. Counterparties flagged as production-only (raw-material suppliers) are returned only to keys with production access (granted in 1C to keys whose employee has a production role); for other keys they do not exist, and their UUIDs in report filters are rejected with 400. Set include_groups=true to also search the customer catalog GROUPS (folders) — UUIDs of groups can be passed to sales_report.filters.customer_ids and will be applied via IN HIERARCHY (matches all customers within the group). Each candidate carries price_type {id,label} — the customer's default price type (null if none); pass its id to price_list.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (name, phone, etc.)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
					"include_groups": map[string]any{
						"type":        "boolean",
						"description": "Include catalog groups (folders) in results. Useful for filtering reports by an entire customer group rather than individual customers.",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveWarehouse,
			Description: "Search warehouses by name or code. Returns a list of matching candidates for disambiguation. Each candidate carries for_production (bool): a production warehouse — where materials are written off and finished goods are received. Those are returned only to keys with production access (granted in 1C to keys whose employee has a production role); without it they do not exist as far as this tool is concerned. Their UUIDs are accepted by production_output / production_consumption / production_document and (with the same access) by stock_balance and availability_report.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (warehouse name or code)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveMaterial,
			Description: "Search raw materials and components (сырьё, комплектующие, тара, этикетки) by name or article. This is the counterpart of resolve_product: the two split the same 1C item catalog and never overlap — resolve_product returns goods for sale, resolve_material returns items flagged as production-only, which resolve_product will never find. Returns id, label, code (артикул) and unit (the unit rates are expressed in). Feed the id into specification_where_used (which products consume this material), specification_explode, product_specification or production_consumption. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (material name or article). Pass a UUID directly to look up a known material.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
					"include_groups": map[string]any{
						"type":        "boolean",
						"description": "Include catalog groups (folders) in results.",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveProduct,
			Description: "Search products by name or code (артикул). Returns a list of matching candidates for disambiguation, each with id, label, code (артикул) and unit (the base unit of measure that stock_balance and availability_report quantities are expressed in). Pass a UUID directly to look up a known product. Set include_groups=true to also search the product catalog GROUPS (товарные группы) — UUIDs of groups can be passed to stock_balance.filters.product_ids, sales_report.filters.product_ids or top_products.filters.product_ids and will be applied via IN HIERARCHY (matches all products within the group); check is_group on each candidate to tell a group apart from a single product before using its id. Each candidate also carries lifecycle fields: status {code,label} (new|active|phasing_out|excluded), status_changed_at (date), markets ([UA|EU|OTHER]) and eu_certification {code,label} (certified|in_process|not_required) — use them to tell an expected sales drop (product being phased out / withdrawn from a market) from an anomaly worth investigating.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (product name or code)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
					"include_groups": map[string]any{
						"type":        "boolean",
						"description": "Include catalog groups (folders) in results. Useful for filtering reports by an entire product group rather than individual products.",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolProductDetails,
			Description: "Batch-fetch lifecycle/status attributes for a list of products or product GROUPS in one call — use it to enrich many SKUs at once (e.g. a whole category) instead of calling resolve_product per item. product_ids accepts leaf product UUIDs and group UUIDs (from resolve_product with include_groups=true), expanded via IN HIERARCHY; up to 500 products are returned. For each product returns id, label, code, group {id,label}, status {code,label} (new|active|phasing_out|excluded), status_changed_at (date), markets ([UA|EU|OTHER]) and eu_certification {code,label} (certified|in_process|not_required). Use it in the weekly category report to classify each SKU's sales drop as expected (being phased out / withdrawn from a market) vs an anomaly.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Product or group UUIDs (from resolve_product). Group UUIDs are expanded via IN HIERARCHY. Up to 500 products returned.",
					},
					"fields": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"label", "code", "group", "status", "status_changed_at", "markets", "eu_certification"}},
						"description": "Optional subset of fields to return (id is always included). Default: all.",
					},
				},
				"required": []string{"product_ids"},
			},
		},
		{
			Name:        ToolResolveSalesChannel,
			Description: "Search sales channels by name. The catalog is hierarchical: returns both parent nodes (e.g. 'B2B', 'B2C') and their children (e.g. 'B2B Online', 'B2B Offline'). Pass a parent node UUID into sales_report.filters.sales_channel_ids to aggregate over all descendants (filter is applied via IN HIERARCHY), or a leaf UUID for a single channel.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (channel name)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveFirm,
			Description: "Search firms (legal entities the documents are issued by — Фирмы / Организации) by name or code. Returns candidates whose UUIDs go into the firm_ids filter or let you read the firm dimension of a report. In multi-company databases an access key may be restricted to a subset of firms — this tool returns only the firms the current key is allowed to see, and reports are limited to the same set even when firm_ids is omitted.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (firm name or code)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolSalesReport,
			Description: "Get sales report from the «РеализацияТоваров» register for a specified period. By default groups by warehouse and customer and returns amount and qty. Filters: customer_ids (accepts both leaf customer UUIDs and customer-group UUIDs — applied via IN HIERARCHY), product_ids (leaf or product-group UUIDs, also IN HIERARCHY — use it to report on one SKU), warehouse_ids, firm_ids (from resolve_firm), sales_channel_ids (accepts both leaf channel UUIDs and parent-node UUIDs like 'B2B'/'B2C' — applied via IN HIERARCHY, captures all descendants), customer_cohort ('new' | 'returning'), price_type_ids (price type of the sales document, from resolve_price_type). Dimensions (group_by): warehouse, customer, product, seller, sales_channel, firm, price_type (price type of the sales document), day, week, month, cohort, product_group, customer_group (cohort = 'new'/'returning'; day/week/month return ISO date strings 'YYYY-MM-DD'; product_group / customer_group aggregate by parent group of the hierarchical catalog — товарная группа / группа контрагентов). Measures: amount, qty, receipts (number of sales documents), avg_check (amount / receipts), customers (COUNT DISTINCT customer), and — for users with the mcp:report:cost permission — cost (purchase cost), profit (amount - cost), margin (profit / amount, percent). customer_cohort='new'|'returning' restricts the sample (new = customer ДатаСоздания within the calendar month preceding the period start). To compare new vs returning side-by-side use group_by=['cohort'] instead of the cohort filter. Reference cells in rows come back as {id,label} objects (no extra resolve call needed). Response also includes period {from,to} and applied_filters (customers, products, warehouses, sales_channels, customer_cohort, new_since) — check it to confirm a filter was actually applied. Use group_by to pick dimensions, measures to pick metrics, top to limit rows, and sort to order results. sort.field must be one of the selected group_by dimensions or measures (otherwise the entry is ignored).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{
								"type":        "string",
								"format":      "date",
								"description": "Start date (YYYY-MM-DD)",
							},
							"to": map[string]any{
								"type":        "string",
								"format":      "date",
								"description": "End date (YYYY-MM-DD)",
							},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"price_type_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Price type UUIDs from resolve_price_type: keep only sales documents with one of these price types. A price type closed to this key fails with permission_denied.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"customer_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by customer IDs (from resolve_customer). Accepts both leaf customer UUIDs and group UUIDs (resolve_customer with include_groups=true) — applied as IN HIERARCHY, so passing a group matches all customers within it.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by warehouse IDs (from resolve_warehouse)",
							},
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product). Accepts both leaf product UUIDs and product-group UUIDs (resolve_product with include_groups=true) — applied as IN HIERARCHY, so passing a group matches all products within it. Use this to analyse a single SKU over time (group_by ['month']) instead of scanning a full product ranking.",
							},
							"sales_channel_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by sales channel IDs (from resolve_sales_channel). Applied as IN HIERARCHY — passing a parent node (e.g. 'B2B') matches all descendant channels.",
							},
							"customer_cohort": map[string]any{
								"type":        "string",
								"enum":        []string{"new", "returning"},
								"description": "Restrict to new (customer created within or after the calendar month preceding period start) or returning customers. Omit to include both.",
							},
							"product_status": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string", "enum": []string{"new", "active", "phasing_out", "excluded"}},
								"description": "Filter by product lifecycle status: new (Новинка), active (Активна), phasing_out (На виводі), excluded (Виведена). Lets you e.g. see sales only for products being phased out. Combine with resolve_product, which returns each product's current status.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"warehouse", "customer", "product", "seller", "sales_channel", "day", "week", "month", "cohort", "product_group", "customer_group", "firm", "price_type"}},
						"description": "Group results by dimensions. day/week/month bucket by document date. cohort splits rows into 'new' vs 'returning' customers. product_group / customer_group aggregate by parent group of the hierarchical catalog. Do not combine a leaf dim with its group (customer+customer_group, product+product_group) — the group column would be fully determined by the leaf and adds no information; the server silently drops the redundant *_group in that case.",
					},
					"measures": map[string]any{
						"type":  "array",
						"items": map[string]any{"type": "string", "enum": []string{"amount", "qty", "receipts", "avg_check", "customers", "cost", "profit", "margin", "list_amount", "discount_amount", "discount_pct"}},
						"description": "Measures to include (default: amount, qty). receipts = COUNT(DISTINCT document), avg_check = amount / receipts, customers = COUNT(DISTINCT customer). cost = purchase cost (закупочная стоимость), profit = amount - cost, margin = profit / amount as a percentage. cost/profit/margin require the mcp:report:cost permission — they are only offered to authorized users (omitted from this enum otherwise); for correct margin/profit totals request them together with amount and cost. " +
							"list_amount = qty × the price of the sales document's price type on the document date, converted to the base currency at that date's rate; discount_amount = list_amount − amount; discount_pct = discount_amount / list_amount × 100. " +
							"Lines with no list price (no price type on the document, no price for the product, or a price type closed to this key) are left out of all three — the discount is measured against the amount of priced lines only. They require the mcp:report:prices permission.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolTopProducts,
			Description: "Get top-N best-selling products for a period. Thin wrapper over sales_report grouped by product and sorted by the selected metric. filters.product_ids narrows the ranking to a product group (IN HIERARCHY). Use this instead of sales_report when the user asks 'top products', 'bestsellers', 'what sold most' — the tool name is a strong hint for LLM tool selection.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"customer_ids":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Restrict to specific customers"},
							"warehouse_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Restrict to specific warehouses"},
							"product_ids":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Restrict to specific products or product groups (from resolve_product; applied as IN HIERARCHY). Pass a group UUID to rank products inside one товарная группа."},
						},
					},
					"by": map[string]any{
						"type":        "string",
						"enum":        []string{"amount", "qty"},
						"description": "Ranking metric (default: amount)",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Number of products to return (default: 10)",
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolCustomerSummary,
			Description: "Get a summary card for a single customer over a period: total amount, qty, number of receipts, average check, last purchase date, and top-N most bought products, plus price_type {id,label} — the customer's default price type (null if none). For users with the mcp:report:cost permission, totals also include cost (purchase cost), profit (amount - cost) and margin (profit / amount, percent). Replaces 3-4 sequential sales_report calls with one. Use when the user asks about a specific customer (e.g. 'how much did X buy', 'tell me about customer Y').",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customer_id": map[string]any{
						"type":        "string",
						"description": "Customer UUID (from resolve_customer)",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Period for the summary",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"top_products": map[string]any{
						"type":        "integer",
						"description": "How many top products to include (default: 5)",
					},
				},
				"required": []string{"customer_id", "period"},
			},
		},
		{
			Name:        ToolStockBalance,
			Description: "Get product stock balance from the «ОстаткиТоваров» register as of a given date. By default groups by both warehouse and product and returns the qty measure. Use group_by to pick dimensions (warehouse, product, product_group, firm), measures to pick metrics (qty, amount, and — where this database offers them — min_qty, rec_qty, reserved_qty, free_qty), top to limit rows, and sort to order (sort.field must be one of the selected group_by dimensions or measures). Use product_group to aggregate by parent group of the hierarchical product catalog (товарная группа), useful for answering questions about totals per group rather than per item. Do not combine product with product_group — the group column would be fully determined by the leaf; the server silently drops the redundant product_group in that case. amount is the stock valued at PURCHASE COST (себестоимость партий), so it requires the mcp:report:cost permission and is omitted from this enum otherwise. Coverage depends on permissions: by default the report shows goods for sale on trading warehouses only. With production access (granted in 1C to keys whose employee has a production role) it also covers the production side — raw materials and components (see resolve_material) on production warehouses (see resolve_warehouse.for_production).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Balance date (YYYY-MM-DD). Defaults to current moment.",
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product; with production access also from resolve_material). Accepts both leaf product UUIDs and group UUIDs (resolve_product with include_groups=true) — applied as IN HIERARCHY, so passing a group matches all products within it.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by warehouse IDs (from resolve_warehouse). A production warehouse id is accepted only with production access; if none of the ids resolves the call fails with 400.",
							},
							"product_status": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string", "enum": []string{"new", "active", "phasing_out", "excluded"}},
								"description": "Filter by product lifecycle status: new (Новинка), active (Активна), phasing_out (На виводі), excluded (Виведена). E.g. product_status=[\"excluded\"] returns the frozen stock still sitting on withdrawn SKUs.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"warehouse", "product", "product_group", "firm"}},
						"description": "Group results by dimensions",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"qty", "amount"}},
						"description": "Measures to include (default: qty)",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolAvailabilityReport,
			Description: "Get product availability (out-of-stock days) over a period from the daily stock register. For each SKU/group × warehouse (and optionally per week) returns oos_days (days out of stock), days (calendar days in the period), availability_pct (fraction 0..1 = in-stock days / days) and avg_qty (average daily balance). Use this to tell a demand-driven sales drop from a supply problem — 'was there simply nothing to sell?'. A day counts as out of stock when the end-of-day balance is <= 0. Items that were never stocked are excluded. Caveat: a SKU that was out of stock for the ENTIRE period (it dropped to zero before the window) has no rows and won't appear — combine with resolve_product status to spot active items with zero availability. Like stock_balance, the report covers trading warehouses and goods for sale; the production side (materials on production warehouses) is included only with production access.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Reporting period (required)",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product; with production access also from resolve_material). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by warehouse IDs (from resolve_warehouse). A production warehouse id is accepted only with production access; if none of the ids resolves the call fails with 400.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"product", "product_group", "warehouse", "week", "firm"}},
						"description": "Group results by dimensions. Default: product + warehouse. Use week to bucket metrics per ISO week; product_group aggregates by the parent товарная группа.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"oos_days", "days", "availability_pct", "avg_qty"}},
						"description": "Measures to include (default: all)",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order (default: oos_days desc). sort.field must be one of the selected group_by dimensions or measures.",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolResolveCash,
			Description: "Search cash desks (кассы) by name or code. Returns matching candidates for disambiguation. Pass a UUID directly to look up a known cash desk. Use the returned id in cash_balance.filters.cash_ids or cash_flow.filters.cash_ids.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (cash desk name or code)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveCostArticle,
			Description: "Search cost articles (статьи затрат) by name or code. The catalog is hierarchical: set include_groups=true to also return groups (cost-article folders). Pass a group UUID into cash_flow.filters.cost_article_ids to aggregate over all articles within it (applied via IN HIERARCHY), or a leaf UUID for a single article. Use the returned id in cash_flow.filters.cost_article_ids.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (cost article name or code)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
					"include_groups": map[string]any{
						"type":        "boolean",
						"description": "Include catalog groups (cost-article folders) in results. Pass a group UUID to cash_flow.filters.cost_article_ids for an IN HIERARCHY filter over the whole group.",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolResolveOperation,
			Description: "Search cash-flow operation types (виды движения денег — e.g. settlements with customers / suppliers / investors) by name. Use the returned id in cash_flow.filters.operation_ids, or pass it as group_by=[\"operation\"] to break cash flow down by operation type.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query (operation type name)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results to return (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        ToolCashBalance,
			Description: "Get cash-on-hand balance from the «ДеньгиВКассе» register as of a given date, broken down by cash desk (касса). Use group_by to pick dimensions (cash, firm), measures (balance), top to limit rows, and sort (sort.field must be a selected dimension or measure). Requires the mcp:report:money permission. NOTE: amounts are in each cash desk's own currency (the register has no currency dimension); the grand total simply sums them, so it is only meaningful when all selected cash desks share one currency.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Balance date (YYYY-MM-DD). Defaults to current moment.",
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"cash_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by cash desk IDs (from resolve_cash)",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"cash", "firm"}},
						"description": "Group results by dimensions (default: cash). firm = owning company of the cash desk.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"balance"}},
						"description": "Measures to include (default: balance).",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolCashFlow,
			Description: "Get cash flow (turnovers) from the «ДвижениеДенежныхСредств» register for a period. Amounts are net of the base currency only (the register stores a duplicate row in the management-accounting currency which is excluded). Measures: inflow (gross money in), outflow (gross money out, positive), net (inflow - outflow). Dimensions (group_by): account (cash desk / bank account), operation (operation type — ВидОперации), analytics (counterparty / cost article / employee / ... — composite, returned as {id,label,kind} where kind is the entity type), firm, day, week, month, document (the document that made the movement — cash order, bank statement, invoice — returned as {id,label,type,number,date,comment}; comment is the document's free-text note, which on cash orders and bank statements often explains what the payment was for). Default groups by operation and returns inflow/outflow/net. Filters: cash_ids (account dimension), operation_ids (operation type), cost_article_ids and customer_ids (both filter the analytics dimension and are combined via OR). sort.field must be a selected dimension or measure. Requires the mcp:report:money permission. Use this for questions like 'how much cash came in/out', 'spending by cost article', 'cash movements by counterparty'.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"cash_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by cash desk IDs (from resolve_cash); applied to the account dimension.",
							},
							"operation_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by operation type IDs (from resolve_operation); applied to the ВидОперации dimension.",
							},
							"cost_article_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter the analytics dimension by cost article IDs (from resolve_cost_article). Accepts both leaf and group UUIDs — applied as IN HIERARCHY. Combined with customer_ids via OR.",
							},
							"customer_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter the analytics dimension by counterparty IDs (from resolve_customer). Combined with cost_article_ids via OR.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"account", "operation", "analytics", "firm", "day", "week", "month", "document"}},
						"description": "Group results by dimensions (default: operation). analytics is a composite dimension (counterparty / cost article / employee / ...) returned as {id,label,kind}. day/week/month bucket by movement date.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"inflow", "outflow", "net"}},
						"description": "Measures to include (default: inflow, outflow, net). inflow/outflow are gross and positive; net = inflow - outflow.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolReceivablesBalance,
			Description: "Get accounts-receivable balances from customers (взаиморасчёты с покупателями) from the «Взаиморасчеты» register as of a given date, broken down by customer. The balance is shown EXPANDED, not netted: receivable (ДЗ — what customers owe us) and advance (авансы полученные — prepayments we still owe goods for) are returned as separate measures, split by the sign of each customer's net balance. Note: the register has no contract/order dimension, so a receivable and an advance of the SAME customer across different deals are already netted into one figure — expansion is across customers, not within one. Dimensions (group_by): customer, firm (default: customer). Measures: receivable, advance, net (= receivable - advance; >0 means the customer is a net debtor). Filters: customer_ids (UUIDs from resolve_customer — applied via IN HIERARCHY, accepts customer-group UUIDs), firm_ids (UA/PL legal entity — use group_by=[\"firm\"] to see the split and to exclude intra-group settlements when consolidating). Requires the mcp:report:money permission. Amounts are in the base currency. sort.field must be a selected dimension or measure.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Balance date (YYYY-MM-DD). Defaults to current moment.",
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"customer_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by customer IDs (from resolve_customer). Accepts both leaf and customer-group UUIDs — applied via IN HIERARCHY.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"customer", "firm"}},
						"description": "Group results by dimensions (default: customer). firm = owning legal entity (UA/PL).",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"receivable", "advance", "net"}},
						"description": "Measures to include (default: receivable, advance, net). receivable = ДЗ (customers owe us), advance = prepayments received (we owe goods), net = receivable - advance.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolPayablesBalance,
			Description: "Get accounts-payable balances to suppliers (расчёты с поставщиками) from the «Взаиморасчеты» register as of a given date, broken down by supplier. Suppliers live in the same counterparty catalog as customers, so supplier UUIDs are resolved via resolve_customer. The balance is shown EXPANDED, not netted: payable (КЗ — what we owe suppliers) and advance (авансы выданные — prepayments we made that suppliers still owe goods for) are returned as separate measures, split by the sign of each supplier's net balance. Note: the register has no contract/order dimension, so a payable and an advance of the SAME supplier across different deals are already netted into one figure — expansion is across suppliers, not within one. Dimensions (group_by): supplier, firm (default: supplier). Measures: payable, advance, net (= payable - advance; >0 means we are a net debtor to the supplier). Filters: supplier_ids (UUIDs from resolve_customer — applied via IN HIERARCHY), firm_ids (UA/PL legal entity — use group_by=[\"firm\"] to see the split and exclude intra-group settlements when consolidating). Requires the mcp:report:money permission. Amounts are in the base currency. sort.field must be a selected dimension or measure.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Balance date (YYYY-MM-DD). Defaults to current moment.",
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"supplier_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by supplier IDs (from resolve_customer — suppliers share the counterparty catalog). Accepts both leaf and group UUIDs — applied via IN HIERARCHY.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"supplier", "firm"}},
						"description": "Group results by dimensions (default: supplier). firm = owning legal entity (UA/PL).",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"payable", "advance", "net"}},
						"description": "Measures to include (default: payable, advance, net). payable = КЗ (we owe suppliers), advance = prepayments issued (suppliers owe goods), net = payable - advance.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolReturnsReport,
			Description: "Customer returns (возвраты товаров от покупателей) for a period — what came back, from whom, to which warehouse, how much and why. sales_report and top_products are NET of returns; use this tool to see the returns themselves: return rate against sales, most-returned products, customers who return the most, return reasons. Only posted documents are counted. Two channels: retail (returns processed in the stores' retail system) and other (online orders, wholesale). Retail returns carry no named customer — the customer cell is empty for them, and a customer_ids filter leaves them out. Dimensions (group_by): customer, warehouse (where the goods were received back), product, product_group, firm, reason (the return reason from the document; empty when not specified), channel ('retail' | 'other'), document (the return document), day, week, month (default: customer, product; day/week/month return ISO date strings). A document dimension cell is {id, label} and may carry type — the 1C document kind (\"Document.<Name>\"); an empty reference has id and type \"\". Measures: qty (in the product's base unit), amount (refund value incl. VAT, in the document currency), documents (count of distinct return documents) — default: qty, amount. Filters: customer_ids (IN HIERARCHY), warehouse_ids, product_ids (IN HIERARCHY, accepts group UUIDs), firm_ids, channel. Response includes period {from,to}. Requires the mcp:report:sales permission. sort.field must be a selected dimension or measure.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"customer_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by customer IDs (from resolve_customer). Leaf or group UUIDs — applied as IN HIERARCHY. Retail returns have no customer and are excluded by this filter.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by the receiving warehouse IDs (from resolve_warehouse).",
							},
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"channel": map[string]any{
								"type":        "string",
								"enum":        []string{"retail", "other"},
								"description": "Only retail returns (store retail system) or only the other ones (online orders, wholesale). Omit for both.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"customer", "warehouse", "product", "product_group", "firm", "reason", "channel", "document", "day", "week", "month"}},
						"description": "Group results by dimensions (default: customer, product). day/week/month bucket by document date — only one of them at a time. Do not combine product with product_group; the redundant one is dropped.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"qty", "amount", "documents"}},
						"description": "Measures to include (default: qty, amount). qty = returned quantity in the base unit; amount = refund value incl. VAT in the document currency; documents = number of distinct return documents.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order (sort.field must be a selected dimension or measure; default amount desc)",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolPurchasesReport,
			Description: "Get goods-purchase turnover (обороты поступления ТМЦ) from «ПриходнаяНакладная» documents for a period — by supplier, product, warehouse or time bucket. Amounts are NET of returns (ВидОперации=Возврат is subtracted) and include VAT — the correct purchases base for a DPO denominator. Only posted documents are counted. CURRENCY: line amounts are stored in the document currency, so `amount` is converted to the base currency at the document's rate; `amount_currency` keeps the raw document-currency figure and is only meaningful together with group_by=[\"currency\"]. IN TRANSIT: an invoice marked «в пути» posts neither stock nor a payable (the goods have not arrived), so by default such documents are EXCLUDED — pass in_transit=true for exactly those, or in_transit=\"any\" for everything; use goods_in_transit for the stock still on its way. Dimensions (group_by): supplier, firm, warehouse, product, product_group, currency, in_transit, day, week, month, delivery_date (default: supplier, month; day/week/month/delivery_date return ISO date strings). Measures: amount (base currency, incl. VAT), amount_currency, amount_without_vat, qty, documents (count of invoices) — default: amount. Filters: supplier_ids (UUIDs from resolve_customer — suppliers share the counterparty catalog; applied via IN HIERARCHY), firm_ids (UA/PL legal entity), product_ids (IN HIERARCHY, accepts group UUIDs), warehouse_ids. Requires the mcp:report:money permission; without production access (granted in 1C to keys whose employee has a production role) the report covers goods for sale only — purchases of raw materials and production suppliers are excluded. sort.field must be a selected dimension or measure.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"supplier_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by supplier IDs (from resolve_customer). Accepts both leaf and group UUIDs — applied via IN HIERARCHY.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product; with production access also from resolve_material). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by receiving warehouse IDs (from resolve_warehouse).",
							},
						},
					},
					"in_transit": map[string]any{
						"description": "Which invoices to count: false (default) — only goods that actually arrived; true — only the ones still «в пути»; \"any\" — both. An in-transit invoice posts no stock movement and no payable, which is why it is excluded by default.",
						"anyOf": []map[string]any{
							{"type": "boolean"},
							{"type": "string", "enum": []string{"any"}},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"supplier", "firm", "warehouse", "product", "product_group", "currency", "in_transit", "day", "week", "month", "delivery_date"}},
						"description": "Group results by dimensions (default: supplier, month). day/week/month bucket by document date; delivery_date buckets by the expected delivery date (ДатаПоставки) — the useful one together with in_transit. Do not combine product with product_group; the redundant one is dropped.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"amount", "amount_currency", "amount_without_vat", "qty", "documents"}},
						"description": "Measures to include (default: amount). amount = purchase sum incl. VAT in the BASE currency (converted at the document's rate), net of returns; amount_currency = the same sum left in the document currency — add group_by=[\"currency\"] or the figure mixes currencies; amount_without_vat = base currency, VAT excluded; qty = quantity, net of returns; documents = number of distinct invoices (not signed by returns).",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolStockTurnover,
			Description: "Get goods turnover — receipts and issues over a PERIOD — from the «ОстаткиТоваров» register, the same one stock_balance reads as of a date. Use it to answer 'how much came in and went out', 'what moved this product' and 'which documents changed the stock of this warehouse'. Dimensions (group_by): warehouse, product, doc_type (kind of document that made the movement: sales invoice, retail receipt, purchase invoice, transfer, stocktaking, production, ...; returned as {id,label,type}, id being the document's metadata name) and document (the document itself, returned as {id,label,type,number,date,comment}). Default: warehouse + product. Measures: qty_in (receipts), qty_out (issues, positive), qty_net = qty_in − qty_out, i.e. the change of the balance over the period; amount_in, amount_out, amount_net are the same movements at PURCHASE COST (себестоимость партий) and require the mcp:report:cost permission (omitted from this enum otherwise). Default: the three qty measures. HOW MOVEMENTS ARE RECORDED: a customer return is a NEGATIVE ISSUE — it lowers qty_out (which can go below zero) and does not appear in qty_in; a transfer is an issue from one warehouse and a receipt to another, so without the warehouse dimension or filter it inflates both qty_in and qty_out while qty_net stays correct. For revenue use sales_report, not this tool. Opening and closing balances are not returned — take them from stock_balance on the period's edges. Totals cover the returned rows only: when top cuts the list, they are not the totals of the whole period. By document over a long period the result is large — narrow it by product or warehouse. Requires the mcp:report:stock permission; without production access, materials and production warehouses are excluded as everywhere else.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type":        "object",
						"description": "Report period",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD), inclusive"},
						},
						"required": []string{"from", "to"},
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product; with production access also from resolve_material). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by warehouse IDs (from resolve_warehouse).",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"warehouse", "product", "doc_type", "document"}},
						"description": "Group results by dimensions (default: warehouse, product)",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"qty_in", "qty_out", "qty_net", "amount_in", "amount_out", "amount_net"}},
						"description": "Measures to include (default: qty_in, qty_out, qty_net)",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order (sort.field must be a selected dimension or measure; default: the first selected measure, desc)",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
				"required": []string{"period"},
			},
		},
		{
			Name:        ToolGoodsInTransit,
			Description: "Stock that is IN TRANSIT as of a date — paid for or ordered, already booked to the firm, but not yet accepted at the warehouse. It lives in a separate 1C register («ОстаткиТоваровВПути»), which is why none of it shows up in stock_balance: a purchase invoice flagged «в пути» posts here instead, and the same document moves the goods into the normal stock register once it is re-posted as arrived. Use it to answer 'what is on its way and when does it land', 'do we need to reorder or is it already coming', and to reconcile a stockout against incoming supply. Dimensions (group_by): warehouse (the destination), product, product_group, firm, status (how far along the delivery is), supplier, document (the source invoice) and delivery_date — the EXPECTED ARRIVAL date (ДатаПоставки from the invoice header; empty means no date was set, not 'no delivery'). Default: warehouse + product. Measures: qty, amount (base currency), amount_in_currency (cost-accounting currency) — both come pre-converted from the register, no rate juggling. Both amounts are what the supplier charges, i.e. purchase cost: they require the mcp:report:cost permission and are omitted from this enum otherwise. Default: qty + amount with that permission, qty alone without it. Rows whose balance nets to zero are omitted — those deliveries already arrived. Requires the mcp:report:stock permission; without production access, materials and production warehouses are excluded as everywhere else.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Balance date (YYYY-MM-DD). Defaults to the current moment.",
					},
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product; with production access also from resolve_material). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by destination warehouse IDs (from resolve_warehouse).",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm. In multi-company databases the key may be limited to a subset of firms; omitting this filter means all firms the key is allowed to see.",
							},
							"status_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by document status IDs. Take them from a call with group_by=[\"status\"] — there is no status resolver.",
							},
							"supplier_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by supplier IDs (from resolve_customer — suppliers share the counterparty catalog). Applied via IN HIERARCHY to the source invoice's counterparty.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"warehouse", "product", "product_group", "firm", "status", "supplier", "document", "delivery_date"}},
						"description": "Group results by dimensions (default: warehouse, product). delivery_date is the expected arrival date (ДатаПоставки of the source invoice), bucketed by day — group by it to get a delivery calendar. Do not combine product with product_group; the redundant one is dropped.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"qty", "amount", "amount_in_currency"}},
						"description": "Measures to include (default: qty, amount). amount is in the base currency, amount_in_currency in the cost-accounting currency — both are stored already converted.",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order (sort.field must be a selected dimension or measure)",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolStockReserves,
			Description: "Reserved stock in detail — WHAT is held, WHERE, FOR WHOM and ON WHICH DOCUMENT. stock_balance answers 'how much is reserved' as a single number (its reserved_qty measure); this tool breaks that number down by customer and by the reserving document. A reservation in this database is a «Расходная накладная» posted with operation type «Резерв»: it holds goods for a customer without shipping them, so the stock is still on hand but not free to sell (see stock_balance.free_qty). Dimensions (group_by): warehouse, product, product_group, customer, firm, document (the reserving invoice), reserved_at (the day the reservation was made) and reserved_until (the day it expires; empty means open-ended). Default: warehouse + product + customer + document — exactly 'who is holding what, where, on which paper'. Measures: qty (reserved quantity) and documents (COUNT DISTINCT of reserving documents; always 1 when grouped by document) — default qty. Use filters.expires_before with today's date to find EXPIRED reservations still holding stock; open-ended reservations are excluded from that filter since they never expire. THE REPORT IS ALWAYS AS OF NOW: the register keeps current state, not history, so there is no date parameter — reserved_at/reserved_until describe the reservations themselves, not a balance date. Rows netting to zero (released reservations) are omitted. Requires the mcp:report:stock permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filters": map[string]any{
						"type":                 "object",
						"description":          "Optional filters",
						"additionalProperties": false,
						"properties": map[string]any{
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by product IDs (from resolve_product). Leaf or group UUIDs — applied as IN HIERARCHY.",
							},
							"warehouse_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by warehouse IDs (from resolve_warehouse).",
							},
							"customer_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by customer IDs (from resolve_customer). Applied as IN HIERARCHY, so a customer-group UUID matches every customer inside it.",
							},
							"firm_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Filter by firm (legal entity) IDs from resolve_firm.",
							},
							"expires_before": map[string]any{
								"type":        "string",
								"format":      "date",
								"description": "Keep only reservations expiring on or before this date (YYYY-MM-DD). Pass today to list EXPIRED reservations that still hold stock. Open-ended reservations (no expiry set) are excluded by this filter.",
							},
						},
					},
					"group_by": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"warehouse", "product", "product_group", "customer", "firm", "document", "reserved_at", "reserved_until"}},
						"description": "Group results by dimensions (default: warehouse, product, customer, document). reserved_at/reserved_until return ISO date strings. Do not combine product with product_group; the redundant one is dropped.",
					},
					"measures": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"qty", "documents"}},
						"description": "Measures to include (default: qty)",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Limit number of rows returned",
					},
					"sort": map[string]any{
						"type":        "array",
						"description": "Sort order (sort.field must be a selected dimension or measure; default qty desc)",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string"},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
					},
				},
			},
		},
		{
			Name:        ToolEventLog,
			Description: "Read the 1C event log (журнал регистрации). List events for a period filtered by severity and/or technical event type, and optionally by user or session — all filters are independent and optional, and the period defaults to the current day. Common questions: 'errors today' → level=[\"error\"]; 'all postings today' → events=[\"_$Data$_.Post\"]; 'logins today' → events=[\"_$Session$_.Start\"]; 'what did user X do' → user=\"X\". To reconstruct what led to an error: first call with level=[\"error\"] (and user, if known) to locate the failure — each event carries its session number and timestamp — then call again with that session number and no level filter to get the full chronological trace of that session up to the error. Events come back in chronological order (oldest first) with date, level, user, user_id (the author's IB-user UUID), event (technical name like _$Data$_.Post), event_presentation, comment, metadata, object, session, transaction_status, computer. For the audit trail of one specific document or catalog item, use object_history instead. NOTE on attribution: each event belongs to the user who AUTHORED it in the log; background/scheduled jobs are recorded under a service user, not a document's 'responsible' person — so a user= filter can legitimately return nothing for changes actually made by a background process (use object_history, or a session filter, to see those). Requires the mcp:admin:eventlog permission (the log contains PII).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"level": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string", "enum": []string{"error", "warning", "information", "note"}},
						"description": "Filter by severity. Omit for all levels. Use [\"error\"] for 'list errors', [\"error\",\"warning\"] for problems.",
					},
					"events": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Filter by technical event names, e.g. _$Data$_.Post (posting), _$Data$_.Update, _$Data$_.New, _$Data$_.Delete, _$Session$_.Start (login). Use this for 'what was posted/created/deleted/logged in'.",
					},
					"user": map[string]any{
						"type":        "string",
						"description": "Optional. Substring of the user's login or full name — resolved to the matching infobase user(s), then events are filtered strictly by those users' IB-user UUID (the id the log stores as the event author). Resolved users are echoed in matched_users; every event also returns user_id. On a busy day a user's events may be sparse — if the result has a 'note', narrow the period with a time window.",
					},
					"session": map[string]any{
						"type":        "integer",
						"description": "Optional. Session number — pull the full action trace of one session (e.g. the session in which an error occurred).",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Time window (defaults to the current day if omitted). IMPORTANT for performance: on a busy base the log is huge and a whole-day scan can TIME OUT — if you know the approximate time (e.g. from object_history), pass a narrow time window. from/to accept a plain date OR a date-time. If the result is capped by limit, the earliest events in the window are returned.",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "description": "Start: YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS"},
							"to":   map[string]any{"type": "string", "description": "End: YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS (a date with no time = end of that day)"},
						},
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of events to return (default 100, max 500).",
					},
				},
			},
		},
		{
			Name:        ToolObjectHistory,
			Description: "Read the 1C event log (журнал регистрации) for a specific OBJECT or object TYPE — who created, changed, posted, unposted or deleted it, and when. Pass object_type plus object_id (UUID) to audit one specific object, or object_type alone for all events of that type in the period. object_type is the full metadata name: for catalog items use 'Catalog.<Name>' (e.g. Catalog.Контрагенты) and get the UUID from resolve_customer/resolve_product/resolve_warehouse; for documents use 'Document.<Name>' (e.g. Document.ДокументОтгрузки) and get the UUID from find_document (by type+number+date). Returns events (chronological) with date, user, event/event_presentation (Создание/Изменение/Проведение/Отмена проведения/Удаление), comment, session. Requires the mcp:admin:eventlog permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"object_type": map[string]any{
						"type":        "string",
						"description": "Full metadata name: 'Document.<Name>' or 'Catalog.<Name>' (e.g. Document.ДокументОтгрузки, Catalog.Контрагенты).",
					},
					"object_id": map[string]any{
						"type":        "string",
						"description": "UUID of the specific object (from find_document for documents, or resolve_* for catalog items). Omit to get events for ALL objects of object_type in the period.",
					},
					"events": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Optional technical event names to narrow to, e.g. _$Data$_.Post (posting), _$Data$_.Update, _$Data$_.New, _$Data$_.Delete.",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Time window (defaults to the current day if omitted). from/to accept a plain date (YYYY-MM-DD) or a date-time (YYYY-MM-DDTHH:MM:SS); a date with no time as 'to' means end of that day.",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "description": "Start: YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS"},
							"to":   map[string]any{"type": "string", "description": "End: YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS"},
						},
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of events to return (default 100, max 500).",
					},
				},
				"required": []string{"object_type"},
			},
		},
		{
			Name:        ToolFindDocument,
			Description: "Find a 1C document by type, number and/or date — returns matching candidates with their UUID (id) so you can audit them with object_history. doc_type is the document metadata name, e.g. 'ДокументОтгрузки' (the 'Document.' prefix is optional). You must provide at least 'number' (substring match) or 'period' (search window). Returns candidates with id, object_type, number, date, posted, deletion_mark, presentation. Requires the mcp:admin:eventlog permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"doc_type": map[string]any{
						"type":        "string",
						"description": "Document metadata name, e.g. ДокументОтгрузки, ПриходнаяНакладная, РозничныйЧек, ЗаказПокупателя, РасходнаяНакладная. 'Document.' prefix optional.",
					},
					"number": map[string]any{
						"type":        "string",
						"description": "Document number or a substring of it.",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Date window to search within",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum candidates to return (default 20, max 100).",
					},
				},
				"required": []string{"doc_type"},
			},
		},
		{
			Name: ToolDocumentCard,
			Description: "Full card of ONE 1C document: header attributes as they are stored, and optionally its tabular sections, its register movements and the documents entered on its basis. " +
				"Use it to explain a single case the reports cannot answer — why a document was not picked up by a scheduled job, what its flags say, which cash order was entered against it. " +
				"Identify the document either by `id` (UUID from find_document or from a report's document dimension) or by `number` (+ `period` to narrow it); an ambiguous number is refused with the list of candidates and their ids. " +
				"doc_type is the document metadata name, e.g. 'РасходнаяНакладная' (the 'Document.' prefix is optional). " +
				"Returns {id, object_type, presentation, header{number,date,posted,deletion_mark}, attributes{...}}, plus tables / movements / related when asked. " +
				"attributes carries every header attribute of that document type under its 1C name, with references rendered as {id,label,type}; string attributes whose name looks like a secret (password, token, key) come back masked. " +
				"movements is a per-register summary (record count and summed resources; for balance registers receipt and expense are netted). related lists documents whose ДокументОснование points at this one. " +
				"Requires the mcp:admin:data permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"doc_type": map[string]any{
						"type":        "string",
						"description": "Document metadata name, e.g. РасходнаяНакладная, ДокументОтгрузки, КассовыйОрдер. 'Document.' prefix optional.",
					},
					"id": map[string]any{
						"type":        "string",
						"description": "Document UUID (from find_document or a report dimension). Preferred — it is unambiguous.",
					},
					"number": map[string]any{
						"type":        "string",
						"description": "Document number or a substring of it, when the UUID is unknown.",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Date window narrowing the search by number",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
					},
					"tables": map[string]any{
						"description": "true for all tabular sections, or an array of section names (e.g. [\"Товары\"]). Omitted — the header only.",
					},
					"table_rows": map[string]any{
						"type":        "integer",
						"description": "Maximum rows per tabular section (default 50, max 500).",
					},
					"movements": map[string]any{
						"type":        "boolean",
						"description": "Add the per-register summary of this document's postings.",
					},
					"related": map[string]any{
						"type":        "boolean",
						"description": "Add documents entered on the basis of this one (ДокументОснование).",
					},
				},
				"required": []string{"doc_type"},
			},
		},
		{
			Name: ToolRegisterRecords,
			Description: "Raw records of one 1C register (регистр сведений or регистр накопления) under a filter — the facts as written, not aggregates. " +
				"Reports answer 'how much'; this answers 'what exactly is stored and since when' — e.g. the carrier status and payment amount of a waybill, or the history of a value that changes over time. " +
				"register is the register metadata name (prefix 'InformationRegister.' / 'AccumulationRegister.' only needed when the same name exists in both). " +
				"filter maps a dimension, resource or attribute NAME to a value: plain string/number/boolean for simple types, the UUID for a reference field with a single reference type, the VALUE NAME for an enum field, or {\"type\":\"Document.X\",\"id\":\"<uuid>\"} for a composite one. An unknown field name is refused rather than silently ignored. " +
				"Returns {register, periodic, fields[], count, truncated, records[]} with every field of the record (Period, Recorder, dimensions, resources, attributes), references as {id,label,type}. " +
				"For balances and turnovers use the stock / money reports instead — this tool does not aggregate. Requires the mcp:admin:data permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"register": map[string]any{
						"type":        "string",
						"description": "Register metadata name, e.g. ДанныеТТН, ТТННакладной. Prefix 'InformationRegister.' or 'AccumulationRegister.' optional.",
					},
					"filter": map[string]any{
						"type":        "object",
						"description": "Field name → value. Reference fields take a UUID (or {type,id}), enum fields take the value name.",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Window on the register's Period field (periodic registers only)",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum records to return (default 50, max 500).",
					},
					"order": map[string]any{
						"type":        "string",
						"enum":        []string{"asc", "desc"},
						"description": "Order by Period: 'desc' (default, newest first) or 'asc'.",
					},
				},
				"required": []string{"register"},
			},
		},
		{
			Name: ToolCatalogItem,
			Description: "Full card of ONE catalog item (элемент справочника): every attribute as stored, plus code, description, parent, owner and the deletion mark. " +
				"The resolve_* tools return only id and label — use this when the SETTINGS behind an item matter (which cash register a delivery service posts to, which firm a warehouse belongs to, what is switched on for a site). " +
				"Identify the item by `id` (UUID from resolve_*), by `code` (exact) or by `name` (substring); an ambiguous name is refused with the candidates and their ids. " +
				"Returns {id, object_type, presentation, header{...}, attributes{...}} and tables when asked; references come as {id,label,type}, and string attributes whose name looks like a secret (password, token, key) come back masked. " +
				"Catalogs that hold nothing but credentials are not readable at all. Requires the mcp:admin:data permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"catalog": map[string]any{
						"type":        "string",
						"description": "Catalog metadata name, e.g. ShipmentService, ТО_КассовыеАппараты, Склады. 'Catalog.' prefix optional.",
					},
					"id": map[string]any{
						"type":        "string",
						"description": "Item UUID (from resolve_*). Preferred — it is unambiguous.",
					},
					"code": map[string]any{
						"type":        "string",
						"description": "Item code, exact match.",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Item description or a substring of it.",
					},
					"tables": map[string]any{
						"description": "true for all tabular sections, or an array of section names.",
					},
					"table_rows": map[string]any{
						"type":        "integer",
						"description": "Maximum rows per tabular section (default 50, max 500).",
					},
				},
				"required": []string{"catalog"},
			},
		},
		{
			Name: ToolJobsStatus,
			Description: "State of the 1C scheduled jobs (регламентные задания): whether each one is switched ON, its schedule, and its last runs with state and error text. " +
				"Whether a job is enabled lives in the infobase, not in the configuration — when a nightly routine 'did not happen', this is the only way to tell a disabled job from a failing one. " +
				"Pass `name` to narrow to one job by a substring of its name, synonym or description; omit it for all of them. " +
				"Returns {count, jobs[{name, synonym, description, method, use, key, schedule, runs[{begin, end, state, error}]}]}. An empty runs list means the run history (which the platform trims) holds nothing, not that the job never ran. " +
				"Requires the mcp:admin:data permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Substring of the job name, synonym or description, e.g. 'Фискализация'.",
					},
					"runs": map[string]any{
						"type":        "boolean",
						"description": "Include the last runs of each job (default true).",
					},
					"runs_limit": map[string]any{
						"type":        "integer",
						"description": "How many runs per job (default 3, max 20).",
					},
				},
			},
		},
		{
			Name: ToolQuery,
			Description: "Run an arbitrary READ-ONLY query in the 1C query language (язык запросов 1С) against the live database. " +
				"Use it for data questions no other tool answers — e.g. which counterparties have '?' in their name. Prefer the dedicated reports and cards when they fit: they know the accounting model, this tool does not. " +
				"The query language only reads data: ВЫБРАТЬ … ИЗ … ГДЕ … СГРУППИРОВАТЬ ПО … УПОРЯДОЧИТЬ ПО. Metadata names are in Russian, as in the configuration: Справочник.Контрагенты, Документ.РасходнаяНакладная, РегистрНакопления.ТоварыНаСкладах.Остатки(&Дата). " +
				"Pass values through parameters, never by splicing them into the text: write &Имя in the query and put Имя in `params`. " +
				"Example: {\"query\": \"ВЫБРАТЬ К.Ссылка, К.Код, К.Наименование ИЗ Справочник.Контрагенты КАК К ГДЕ К.Наименование ПОДОБНО &Маска\", \"params\": {\"Маска\": \"%?%\"}}. " +
				"In ПОДОБНО, % is any substring and _ any single character; '?' has no special meaning. " +
				"A reference parameter is {\"type\": \"Справочник.Контрагенты\", \"id\": \"<UUID>\"} (UUIDs come from resolve_* or from a previous query), e.g. ГДЕ Д.Контрагент = &Контрагент. " +
				"Other parameter types: string, number, boolean, date as 'YYYY-MM-DDTHH:MM:SS' (local time of the database, no zone), enum value {\"type\": \"Перечисление.X\", \"value\": \"<value name>\"}, and an array of any of these for В (&Список). " +
				"Rows are fetched up to `limit` (default 1000, max 10000); the query text is not rewritten, so add ПЕРВЫЕ N or a tighter ГДЕ yourself for big tables. truncated=true means there were more rows than limit — do not treat the result as complete. " +
				"A batch (several queries separated by ';', e.g. with ПОМЕСТИТЬ into temporary tables) is allowed; only the LAST query of the batch is returned. " +
				"Returns {columns[{name, types[]}], rows[[...]], count, truncated, elapsed_ms}; references come as {id,label,type} with an English metadata prefix in type (Catalog.Контрагенты, Document.X — both prefixes are accepted in params), enum values as {label,type}, primitive column types as their 1C name (Строка, Число, Дата), dates as stored. " +
				"A syntax or execution error comes back as the 1C error text — fix the query and retry. Every call is audited with its full text. " +
				"Requires the mcp:admin:query permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Query text in the 1C query language, Russian metadata names, values as &Parameters.",
					},
					"params": map[string]any{
						"type":        "object",
						"description": "Parameter name (without &) → value: string, number, boolean, ISO date, {type,id} reference, {type,value} enum value, or an array of these.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum rows to return (default 1000, max 10000).",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name: ToolProductSpecification,
			Description: "Bill of materials (спецификация) for a product as of a date: which materials go into it and at what rate. " +
				"Rates come from the «MaterialSpecification» register, read as a slice at `date`, so you can ask what the composition looked like at any past moment. " +
				"A composition is identified by FOUR keys: product + matrix (матрица) + composition_type (тип состава) + production_group (группировка производства). " +
				"If you omit those three modifiers, every variant of the product's composition is returned — each row carries them as columns, so check them before summing anything. " +
				"Columns: product, material, article, unit, qty_per_unit (rate per one unit of product), qty_total (rate × qty), is_main_raw (основное сырьё), matrix, composition_type, production_group, spec_date, spec_document. " +
				"Use specification_cost for the same data valued at material prices. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_id": map[string]any{
						"type":        "string",
						"description": "Product UUID (from resolve_product). Either product_id or product_ids is required.",
					},
					"product_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Several product UUIDs at once. Leaf products only — group UUIDs will not match (a composition is defined per item).",
					},
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Read the composition as of this date (YYYY-MM-DD). Defaults to now.",
					},
					"qty": map[string]any{
						"type":        "number",
						"description": "Quantity of product to compute qty_total for (default: 1). May be fractional.",
					},
					"matrix_id": map[string]any{
						"type":        "string",
						"description": "Narrow to one matrix (матрица) variant of the composition.",
					},
					"composition_type_id": map[string]any{
						"type":        "string",
						"description": "Narrow to one composition type (тип состава).",
					},
					"production_group_id": map[string]any{
						"type":        "string",
						"description": "Narrow to one production group (группировка производства).",
					},
				},
			},
		},
		{
			Name: ToolSpecificationCost,
			Description: "Planned material cost of a product per its bill of materials: the same rows as product_specification plus `price` (material price as of the date) and `amount` (qty_total × price), with an `amount` total. " +
				"This is the PLANNED cost from the composition, not the actual cost of a production run — for actuals use production_document (FIFO cost of materials actually written off). " +
				"Prices come from the «ЦеныТоваров» register; price_type defaults to «ЦенаЗакупки» (purchase price). " +
				"Note that only materials are costed: the configuration keeps no labour or overhead in production, so this is a materials-only cost. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_id":  map[string]any{"type": "string", "description": "Product UUID (from resolve_product). Either product_id or product_ids is required."},
					"product_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Several product UUIDs at once."},
					"date":        map[string]any{"type": "string", "format": "date", "description": "Composition and prices as of this date (YYYY-MM-DD). Defaults to now."},
					"qty":         map[string]any{"type": "number", "description": "Quantity of product to cost (default: 1)."},
					"price_type_id": map[string]any{
						"type":        "string",
						"description": "Price type UUID to value materials with (from resolve_price_type). Defaults to «ЦенаЗакупки» (purchase price) — the same type the production document itself uses. The type actually applied comes back as price_type {id,label}.",
					},
					"matrix_id":           map[string]any{"type": "string", "description": "Narrow to one matrix variant."},
					"composition_type_id": map[string]any{"type": "string", "description": "Narrow to one composition type."},
					"production_group_id": map[string]any{"type": "string", "description": "Narrow to one production group."},
				},
			},
		},
		{
			Name: ToolResolvePriceType,
			Description: "Search price types (типы цен) by name or code; an empty query lists all of them. " +
				"Each candidate carries id, label, code, currency {code} (ISO 4217), vat_included, category " +
				"(purchase|cost|wholesale|retail|rrp|other), calculation (manual|calculated), base_price_type {id,label}, " +
				"markup_percent, is_active and last_set_at (date of the latest price record — tells a price type in use from an abandoned one). " +
				"Pass the returned id to price_list.price_type_ids, price_history.price_type_ids or specification_cost.price_type_id. " +
				"Requires the mcp:report:prices permission; purchase and cost price types are returned only to users with mcp:report:cost, " +
				"and a price type nobody has classified yet is not returned at all.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search by name or code. Empty string lists all price types; a UUID looks up that one type.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results (default: 50, max 100).",
					},
					"include_inactive": map[string]any{
						"type":        "boolean",
						"description": "Also return price types marked for deletion (default: false). price_list accepts them either way — they hold historical prices.",
					},
				},
			},
		},
		{
			Name: ToolPriceList,
			Description: "Get product prices from the «ЦеныТоваров» register as of a date (latest record per product and price type) " +
				"for 1-10 price types from resolve_price_type. Filters: product_ids (leaf or group UUIDs, applied via IN HIERARCHY), product_status, markets. " +
				"Rows: product {id,label,code}, product_group, price_type, price, currency, vat_included, unit, unit_factor " +
				"(to the base unit used by sales_report and stock_balance), set_at, is_calculated. " +
				"only_with_price=false also returns products with no price (price=null) — use it to find gaps in a price list. " +
				"layout=wide gives one row per product with a prices object keyed by price type id. " +
				"currency=base adds price_base converted at the rate on the date. Prices are never recalculated for VAT — check vat_included. " +
				"Response: date, applied_filters, total_rows, has_more, rows. top is capped at 5000; use offset while has_more is true. " +
				"A price type id that does not exist fails with invalid_price_type, one closed to this key with permission_denied — never an empty result. " +
				"Requires mcp:report:prices; purchase and cost price types require mcp:report:cost.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"price_type_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "1 to 10 price type UUIDs from resolve_price_type.",
					},
					"date": map[string]any{
						"type":        "string",
						"format":      "date",
						"description": "Prices as of this date (YYYY-MM-DD, end of day). Defaults to now.",
					},
					"filters": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Product or product-group UUIDs (from resolve_product; with production access also from resolve_material). Groups are expanded via IN HIERARCHY and never appear as rows.",
							},
							"product_status": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string", "enum": []string{"new", "active", "phasing_out", "excluded"}},
								"description": "Product lifecycle status, as in sales_report.",
							},
							"markets": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string", "enum": []string{"UA", "EU", "OTHER"}},
								"description": "Markets the product may be sold in (as in product_details.markets).",
							},
						},
					},
					"only_with_price": map[string]any{
						"type":        "boolean",
						"description": "Default true. false also returns products with no price for a type (price=null, set_at=null).",
					},
					"layout": map[string]any{
						"type":        "string",
						"enum":        []string{"long", "wide"},
						"description": "long (default): one row per product × price type. wide: one row per product, prices nested under prices[<price type id>].",
					},
					"currency": map[string]any{
						"type":        "string",
						"enum":        []string{"native", "base"},
						"description": "native (default): price in the currency of the price type. base: also price_base and rate in the base currency as of date.",
					},
					"sort": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string", "enum": []string{"product", "code", "product_group", "price_type", "price", "set_at"}},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
						"description": "Sort order (default: product name ascending).",
					},
					"top": map[string]any{
						"type":        "integer",
						"description": "Rows per page (default 1000, max 5000).",
					},
					"offset": map[string]any{
						"type":        "integer",
						"description": "Rows to skip (default 0). Continue with offset += top while has_more is true.",
					},
				},
				"required": []string{"price_type_ids"},
			},
		},
		{
			Name: ToolPriceHistory,
			Description: "Get every price change in a period from the «ЦеныТоваров» register: one row per register record with product, price_type, date, price, currency, " +
				"prev_price, change_abs, change_pct and the price-setting document {id,label}. Requires period and 1-10 price_type_ids; " +
				"product_ids (leaf or group UUIDs, IN HIERARCHY) narrows the scope. " +
				"include_opening=true (default) adds the price in force at period.from (is_opening=true) for each product and price type that changed within the period; " +
				"prev_price of the first change is that opening price, null when there was none. " +
				"A price of exactly 0, 0.01 or 0.1 is a placeholder, not a real price (is_placeholder, prev_is_placeholder): when either side is one, change_abs and change_pct are null. " +
				"Sorting by change_abs or change_pct puts rows without a change (no prev_price, a placeholder, is_opening) last in either direction. " +
				"Use it for questions like 'which prices changed since a date and by how much'. Purchase prices are recorded per firm, so several rows on one date are normal. " +
				"Response: period, applied_filters, total_rows, has_more, rows. top is capped at 5000. " +
				"Requires mcp:report:prices; purchase and cost price types require mcp:report:cost.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"period": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date"},
							"to":   map[string]any{"type": "string", "format": "date"},
						},
						"required":    []string{"from", "to"},
						"description": "Inclusive date range (YYYY-MM-DD).",
					},
					"price_type_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "1 to 10 price type UUIDs from resolve_price_type.",
					},
					"filters": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"product_ids": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "Product or product-group UUIDs (IN HIERARCHY).",
							},
						},
					},
					"include_opening": map[string]any{
						"type":        "boolean",
						"description": "Default true: add the price in force at period.from for every product × price type that changed in the period.",
					},
					"sort": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field": map[string]any{"type": "string", "enum": []string{"date", "product", "price_type", "price", "change_abs", "change_pct"}},
								"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
							},
						},
						"description": "Sort order (default: date ascending). change_abs and change_pct put rows without a change last in either direction.",
					},
					"top":    map[string]any{"type": "integer", "description": "Rows per page (default 1000, max 5000)."},
					"offset": map[string]any{"type": "integer", "description": "Rows to skip (default 0)."},
				},
				"required": []string{"period", "price_type_ids"},
			},
		},
		{
			Name: ToolSpecificationExplode,
			Description: "Multi-level explosion (разузлование) of a bill of materials: any material that has its own composition is expanded further, down to raw materials. " +
				"Answers 'what raw materials does making N of this actually consume', which product_specification cannot — it only shows the first level, including semi-finished items. " +
				"Rows are flat with `level` (1 = direct materials) and `path` (chain from the top product), plus `has_spec` telling whether a material is itself further expandable. " +
				"The matrix / composition_type / production_group modifiers apply to the TOP level only — a semi-finished item may have its composition registered under a different matrix, and filtering deeper levels would silently truncate the tree. " +
				"Guards: recursion stops at max_depth, a material already seen in the same branch is not expanded again (cycle), and the result is capped at 2000 rows — check the `truncated` flag. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_id": map[string]any{"type": "string", "description": "Product UUID to explode (from resolve_product). Required."},
					"date":       map[string]any{"type": "string", "format": "date", "description": "Compositions as of this date (YYYY-MM-DD). Defaults to now."},
					"qty":        map[string]any{"type": "number", "description": "Quantity of the top product (default: 1). qty_total on every level is scaled by it."},
					"max_depth": map[string]any{
						"type":        "integer",
						"description": "How many levels to expand (default 3, max 10). Rows with has_spec=true at the deepest level mean the tree continues below max_depth.",
					},
					"with_cost": map[string]any{
						"type":        "boolean",
						"description": "Add price/amount columns valued at price_type_id (default «ЦенаЗакупки»).",
					},
					"price_type_id":       map[string]any{"type": "string", "description": "Price type UUID for with_cost (from resolve_price_type). Defaults to «ЦенаЗакупки»."},
					"matrix_id":           map[string]any{"type": "string", "description": "Narrow the TOP level to one matrix variant."},
					"composition_type_id": map[string]any{"type": "string", "description": "Narrow the TOP level to one composition type."},
					"production_group_id": map[string]any{"type": "string", "description": "Narrow the TOP level to one production group."},
				},
				"required": []string{"product_id"},
			},
		},
		{
			Name: ToolSpecificationWhereUsed,
			Description: "Reverse explosion: which products contain a given material, and at what rate per unit. " +
				"Use it for impact questions — 'this raw material got more expensive / is out of stock, which products are affected'. " +
				"Only CURRENT compositions are returned: a material dropped from a composition by a newer «СпецификацияМатериалов» document does not show up, even though its old record still lives in the register slice. " +
				"Columns: material, product, qty_per_unit, matrix, composition_type, production_group, spec_date, spec_document. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"material_id": map[string]any{
						"type":        "string",
						"description": "Material UUID (from resolve_material). Either material_id or material_ids is required.",
					},
					"material_ids":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Several material UUIDs at once."},
					"date":                map[string]any{"type": "string", "format": "date", "description": "Compositions as of this date (YYYY-MM-DD). Defaults to now."},
					"matrix_id":           map[string]any{"type": "string", "description": "Narrow to one matrix variant."},
					"composition_type_id": map[string]any{"type": "string", "description": "Narrow to one composition type."},
					"production_group_id": map[string]any{"type": "string", "description": "Narrow to one production group."},
					"limit":               map[string]any{"type": "integer", "description": "Maximum rows to return (default 100, max 500)."},
				},
			},
		},
		{
			Name: ToolSpecificationVersions,
			Description: "Change history of a product's bill of materials: one version per «СпецификацияМатериалов» document that changed it, newest first, each with its full material list and a diff against the previous version. " +
				"Answers 'when and how did the recipe change' — e.g. to explain a jump in material cost. " +
				"The diff is computed against the previous version OF THE SAME variant (matrix + composition_type + production_group): variants live in parallel and comparing across them is meaningless. " +
				"Unlike the other tools here, the result is not a columns/rows table but {product, total_versions, versions:[{date, document, matrix, composition_type, production_group, materials[], changes:{added,removed,changed}, is_first}]}. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_id": map[string]any{"type": "string", "description": "Product UUID (from resolve_product). Required."},
					"period": map[string]any{
						"type":        "object",
						"description": "Optional window to limit history to. Omit for the whole history.",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
					},
					"matrix_id":           map[string]any{"type": "string", "description": "Narrow to one matrix variant."},
					"composition_type_id": map[string]any{"type": "string", "description": "Narrow to one composition type."},
					"production_group_id": map[string]any{"type": "string", "description": "Narrow to one production group."},
					"limit":               map[string]any{"type": "integer", "description": "Maximum versions to return, newest first (default 10, max 50)."},
				},
				"required": []string{"product_id"},
			},
		},
		{
			Name: ToolSpecificationList,
			Description: "Inventory of bills of materials. Default mode lists products that HAVE a composition — one row per variant: product, matrix, composition_type, production_group, materials_count, spec_date, spec_document (plus total_variants and a truncated flag). " +
				"With missing_only=true it flips around and lists products that were PRODUCED in `period` but have NO composition as of the date — the usual cause of the «Не задан состав для продукции» error when filling materials in a production document. " +
				"In that mode columns are product, produced_qty, documents, last_production_date, and only assembly operations are counted. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"missing_only": map[string]any{
						"type":        "boolean",
						"description": "List products produced in `period` that have no composition, instead of listing existing compositions.",
					},
					"period": map[string]any{
						"type":        "object",
						"description": "Production period — used by missing_only mode (defaults to today, so pass it explicitly).",
						"properties": map[string]any{
							"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
							"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
						},
					},
					"date":                map[string]any{"type": "string", "format": "date", "description": "Compositions as of this date (YYYY-MM-DD). Defaults to now."},
					"product_ids":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Narrow to these products."},
					"matrix_id":           map[string]any{"type": "string", "description": "Narrow to one matrix variant."},
					"composition_type_id": map[string]any{"type": "string", "description": "Narrow to one composition type."},
					"production_group_id": map[string]any{"type": "string", "description": "Narrow to one production group."},
					"limit":               map[string]any{"type": "integer", "description": "Maximum rows (default 200, max 500; 100 in missing_only mode)."},
				},
			},
		},
		{
			Name: ToolProductionOutput,
			Description: "Production OUTPUT turnover from posted «Производство» documents for a period — what was manufactured. Reads the Продукция table of the document. " +
				"By default only ASSEMBLY (сборка) operations are counted: disassembly is the mirror operation, where the Продукция table holds what was taken apart, and summing both into one 'produced' figure is wrong. Pass operation_type to change that; the effective value is echoed in applied_filters. " +
				"Dimensions (group_by): product, product_group, warehouse (склад продукции), employee, matrix, composition_type, production_group, firm, operation, document, day, week, month (default: product, month). " +
				"Measures: qty, amount (incl. VAT), amount_novat, documents, plus plan/fact — qty_plan, raw_qty_plan, qty_variance (fact − plan). Plan fields are not always filled in, so a zero plan means 'not planned', not 'zero output'. " +
				"Amounts here are the sums entered in the document; for the actual FIFO cost of a run use production_document. Requires the mcp:report:cost permission. sort.field must be a selected dimension or measure.",
			InputSchema: productionSchema(true),
		},
		{
			Name: ToolProductionConsumption,
			Description: "Material CONSUMPTION from posted «Производство» documents for a period — what was written off. Reads the Материалы table of the document. " +
				"This table carries both the material and the product it was consumed for, so `material` and `product` can be combined in group_by to get cost of materials per manufactured item. " +
				"By default only ASSEMBLY (сборка) operations are counted (in disassembly this table is what comes OUT, not what is consumed); pass operation_type to change that. " +
				"Dimensions (group_by): material, material_group, product (the item it went into), product_group, warehouse (склад материалов), matrix, composition_type, production_group, firm, operation, document, day, week, month (default: material, month). " +
				"Measures: qty, amount (incl. VAT), amount_novat, documents. " +
				"Amounts are the sums entered in the document, NOT the FIFO cost the batch accounting actually wrote off — for that use production_document. Requires the mcp:report:cost permission.",
			InputSchema: productionSchema(false),
		},
		{
			Name: ToolProductionDocumentDetail,
			Description: "Full detail of one «Производство» document: header, both tables and its actual register movements. " +
				"Use it to explain a single production run, or to compare planned and actual cost. Get the document UUID from production_output/production_consumption with group_by=[\"document\"] (or from find_document). " +
				"Returns {document, products[], materials[], movements[], summary}. movements are the real «ОстаткиТоваров» postings (direction expense/receipt, warehouse, product, batch, qty, amount). " +
				"summary.cost_written_off is the ACTUAL FIFO cost of the materials consumed (computed by batch accounting), while summary.cost_received is what was capitalised for the output; summary.difference is the gap between them, and output_amount / materials_amount are the sums as typed into the document. " +
				"Note: the configuration has no waste accounting (the Отходы table carries no fields) and no labour or overhead in production. Requires the mcp:report:cost permission.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"document_id": map[string]any{
						"type":        "string",
						"description": "UUID of the «Производство» document.",
					},
				},
				"required": []string{"document_id"},
			},
		},
	}
}

// productionSchema строит схему production_output / production_consumption. Схемы отличаются
// только набором измерений и мер: сотрудник и план живут в ТЧ Продукция, а связка
// материал→изделие — в ТЧ Материалы. Общая часть (период, вид операции, фильтры, top, sort)
// одинакова, поэтому собирается здесь, а не дублируется двумя литералами.
func productionSchema(output bool) map[string]any {
	dims := []string{"product", "product_group", "warehouse", "matrix", "composition_type",
		"production_group", "firm", "operation", "document", "day", "week", "month"}
	measures := []string{"qty", "amount", "amount_novat", "documents"}

	if output {
		dims = append(dims, "employee")
		measures = append(measures, "qty_plan", "raw_qty_plan", "qty_variance")
	} else {
		dims = append(dims, "material", "material_group")
	}

	filters := map[string]any{
		"product_ids": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
			"description": "Manufactured item UUIDs (from resolve_product); accepts group UUIDs — applied via IN HIERARCHY. " +
				"In production_consumption this filters the product a material was consumed FOR, not the material itself.",
		},
		"warehouse_ids": map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "Warehouse UUIDs (from resolve_warehouse): склад продукции for output, склад материалов for consumption.",
		},
		"matrix_ids":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Matrix (матрица) UUIDs, taken from a prior call with group_by=[\"matrix\"] — there is no separate resolver."},
		"composition_type_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Composition type UUIDs, taken from a prior call with group_by=[\"composition_type\"]."},
		"production_group_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Production group UUIDs, taken from a prior call with group_by=[\"production_group\"]."},
		"firm_ids":             map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Firm (legal entity) UUIDs from resolve_firm. Omitting the filter means all firms the key is allowed to see."},
	}

	if output {
		filters["employee_ids"] = map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "Employee UUIDs, taken from a prior call with group_by=[\"employee\"] — there is no employee resolver.",
		}
	} else {
		filters["material_ids"] = map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "Material UUIDs (from resolve_material); accepts group UUIDs — applied via IN HIERARCHY.",
		}
	}

	defaultDim := "product"
	if !output {
		defaultDim = "material"
	}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"period": map[string]any{
				"type":        "object",
				"description": "Report period",
				"properties": map[string]any{
					"from": map[string]any{"type": "string", "format": "date", "description": "Start date (YYYY-MM-DD)"},
					"to":   map[string]any{"type": "string", "format": "date", "description": "End date (YYYY-MM-DD)"},
				},
				"required": []string{"from", "to"},
			},
			"operation_type": map[string]any{
				"type":        "string",
				"enum":        []string{"assembly", "disassembly", "all"},
				"description": "Which production operations to count (default: assembly). 'all' mixes assembly and disassembly — group_by ['operation'] to keep them apart.",
			},
			"filters": map[string]any{
				"type":                 "object",
				"description":          "Optional filters",
				"additionalProperties": false,
				"properties":           filters,
			},
			"group_by": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string", "enum": dims},
				"description": "Group results by dimensions (default: " + defaultDim + ", month). day/week/month return ISO date strings; operation returns 'assembly'/'disassembly'.",
			},
			"measures": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string", "enum": measures},
				"description": "Measures to include (default: qty, amount).",
			},
			"top": map[string]any{"type": "integer", "description": "Limit number of rows returned"},
			"sort": map[string]any{
				"type":        "array",
				"description": "Sort order",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"field": map[string]any{"type": "string"},
						"dir":   map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
					},
				},
			},
		},
		"required": []string{"period"},
	}
}
