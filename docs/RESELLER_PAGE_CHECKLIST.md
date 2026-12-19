# Reseller Page Checklist — পুরনো PHP SP/SSP panel বনাম Go

Sophia-র পদ্ধতি (2026-12-18): প্রতিটা panel-এর reference ধরে প্রতিটা page হুবহু।
এই ফাইল RESELLER (SP + SSP) অংশের; dashboard বাদ (আলাদা কাজ)।

- পুরনো: `php-source/resources/views/sp/**` (dashboard-সহ 18 blade),
  `ssp/**` (dashboard-সহ 15 blade), `layouts/{sp,ssp}/partials/side-bar`,
  `routes/{sp,ssp}.php`। Dashboard বাদে check: SP 17 + SSP 14 = **31 page**।
- নতুন: Go `resources/js/pages/Reseller*.tsx`, `QueueMonitor.tsx`,
  `ProfitLoss.tsx`, `WhiteLabel.tsx`, `MailSettings.tsx`,
  `components/{ResellerChild,ResellerGatewayForm}.tsx`,
  `handlers/reseller/{pages,reseller,parity}.go`।
- চিহ্ন: ✅ মিলেছে · 🟡 আংশিক/নাম-রূপ বদলে আছে · ❌ কম আছে (কারণসহ)।
- টাকা Go-তে paisa-তে (100 paisa = ৳1), পুরনোতে BDT দশমিক (rate 4 decimal)।
  Label-এ paisa লেখা আছে, তবে হুবহু মিল নয় — সিদ্ধান্ত দরকার (নিচে)।
- Downline isolation: Go handler-এ direct child (`parent_id = actor`),
  নিজের recharge (`reseller_id = actor`), নিজের gateway (`user_id = actor`)
  ছাড়া 403/404 — ✅ অক্ষত (code পড়ে যাচাই; test চালানো বাকি, নিচে দেখুন)।


## Round 2 update (2026-12-18 রাত, এই কাজে)

পূরণ হয়েছে (code+build+test; route snippet parent wiring বাকি যেখানে বলা):

- ✅ Child Edit page (`ResellerChildEdit` + `ChildEdit/ChildUpdate`):
  name/username/email/phone/password(blank=আগেরটা)+confirm/company(SSP)/
  status(active/pending/suspend)/rate, Login As, Cancel/Back.
  **Route wiring বাকি** (নিচে snippet) — wiring ছাড়া Edit link 404।
- ✅ Create form: Username (blank=email থেকে auto, collision-এ suffix),
  Confirm Password (mismatch refuse), Company/Brand (SSP), Cancel/Back.
- ✅ Search-এ username (sub/customer/tariff), recharge search-এ
  username/name/phone/email।
- ✅ SP customers hierarchy: direct + SSP-under, All/Direct/SSP pill,
  Account Hierarchy badge, grandchild Login-As only (edit/rate/status
  direct-only, isolation অক্ষত)।
- ✅ Tariffs: 4-5 summary card, role tab count, Clear, ☐ select +
  bulk toolbar + Set Tariff for Selected (direct-only bulk update,
  **route wiring বাকি**), NM আগে, username, margin ↑/↓।
- ✅ Recharge requests: View Receipt, approve/reject confirm, Reset,
  @username/phone, Processed label, My Balance + Recharge link।
- ✅ My-recharge: gateway বাছলে Payment Details/instructions + logo +
  charge%, sender phone, receipt upload (image/PDF 2MB,
  `uploads/receipts/`), history-তে receipt view; gateway
  phone_required/accept_img enforce।
- ✅ Gateways: Logo column + upload (`uploads/gateways/`), type badge,
  charge % (`charge_percent_x100`, 1.50% = 150) + flat paisa দুটোই,
  phone_required/accept_img checkbox+badge, delete confirm,
  empty-state Add Your First Gateway, Cancel/Back। Migration
  `2026_12_18_190090_reseller_parity_columns` (gateway image/charge%/
  flags + recharge attachment)।
- ✅ Queue monitor UI: LIVE pulse, 2s/5s/10s/Pause/Refresh, downline
  selector + breadcrumb + Reset, KPI (queued/sent/delivered/failed/
  cancelled/delivery%/TPS), per-SMS cancel/retry + bulk
  cancel-pending/retry-failed (confirm-সহ, backend scope-check)।
- ✅ Profit/Loss: Export CSV + Print, preset (this_month-সহ), From/To +
  account/operator/route filter + Reset, 6 KPI, route financials,
  daily flow bar, operator breakdown, top accounts। (আগের props
  mismatch bug-ও ঠিক: handler এখন rows/KPI পাঠায়।)
- ✅ Traffic: Export CSV (**route wiring বাকি**) + Print, preset,
  keyword/user/operator/status/sender/From-To filter + Reset, KPI
  (recipients/SLA/fail%/pending/charged), daily trend, operator
  distribution + Telco SLA table, detailed log।
- ✅ White Label: Company/Brand Name field (`company_name`), label,
  CNAME/A badge + নির্দেশনা।
- ✅ Mail: label/*, test recipient default নিজের email, host ছাড়া
  disabled, Gmail App Password note।
- ✅ Page গুলোতে পুরনো ধাঁচের inline-SVG icon, status/role/M-NM badge,
  outline action button, হালকা নীল table head। Sidebar/Layout ছোঁয়া
  হয়নি (parent-এর কাজ)।

বাকি / সিদ্ধান্ত:

- 🟡 Rate/Balance/Set-Tariff modal-এর বদলে inline form (confirm আছে)।
- 🟡 Gateway edit আলাদা page নয়, list-এ inline expand।
- 🟡 My-recharge gateway backend-এ এখনো optional (manual/mock option
  আছে); PHP-তে বাধ্যতামূলক। Charge % amount-এ যোগ হয় না, শুধু
  দেখানো/সংরক্ষণ — হিসাব বদলালে সিদ্ধান্ত লাগবে।
- 🟡 টাকা paisa-তেই (BDT দশমিক নয়) — আগের সিদ্ধান্ত-বাকি।
- 🟡 Queue: workers/TPS reseller-এর জন্য আনুমানিক (last-minute
  throughput); campaign-cancel UI নেই (backend route আছে)।
- Route snippet (parent `routes/web.go`-তে reseller block-এ বসাবে):

```go
route.Get("/reseller/children/{child}/edit", reseller.ChildEdit).Name("reseller.children.edit")
route.Put("/reseller/children/{child}", reseller.ChildUpdate).Name("reseller.children.update")
route.Post("/reseller/tariffs/bulk", reseller.TariffsBulkUpdate).Name("reseller.tariffs.bulk")
route.Get("/reseller/traffic-reports/export", reseller.TrafficExport).Name("reseller.traffic-reports.export")
```

- Test: নতুন `reseller_parity2_test.go` — create/hierarchy/gateway+
  receipt/white-label+reports 4/4 PASS; edit+bulk test route wiring-এর
  আগে 404 (প্রত্যাশিত), wiring-এর পর চালাতে হবে। Existing reseller/
  queue/white-label test PASS। `go vet ./...`, `npm run types:check`,
  `npm run build` PASS।


## Design / icon (sidebar, card, table, button)

পুরনো: কালো sidebar, menu icon FontAwesome — Dashboard `fa-th-large`,
Sub Resellers `fa-sitemap`, Customers `fa-users`, Tariff `fa-tags`,
Recharge `fa-money-bill-wave`, Gateways `fa-credit-card`,
Live Monitoring `fa-satellite-dish` + সবুজ LIVE badge, Reports
`fa-chart-line`, Settings `fa-cog`, Send SMS (User Portal) `fa-paper-plane`
(নতুন tab)। Page card সাদা shadow, header-এ icon + bold title, primary
button নীল, table head `table-light`, status badge সবুজ/হলুদ/লাল,
action ছোট outline button (Login As primary, Rate info, Balance success,
Edit secondary)।

Go যাচাই:
- 🟡 Layout-এ admin ধাঁচ (কালো 300px sidebar, `#4876FF` hover/active,
  `#ecf1f9` content, সাদা card, primary button) আগেই আছে — এই কাজে
  Layout.tsx ছোঁয়া নিষেধ, তাই sidebar menu/icon/LIVE badge/User Portal
  link যাচাই-ঠিক করা যায়নি; parent-এর Layout কাজে মেলাতে হবে।
- ❌ Reseller page গুলোতে পুরনো icon নেই (শুধু text/link), status badge-এর
  বদলে রঙিন text, table head `slate-50` (পুরনো হালকা নীলচে নয়),
  Rate/Balance modal-এর বদলে inline form, Login As amber text link
  (পুরনো primary button নয়)। কাজ একই, design হুবহু নয়।
- 🟡 বাংলা/ইংরেজি মেশানো label (পুরনো পুরো ইংরেজি + `__()` translation)।

## SP panel (17 page, dashboard বাদে)

### SP-1. Sub Resellers list (`sp/ssps/index`)
- পুরনো column: #, Name/Username (@username), Contact (email+phone),
  Balance, Masking Rate (M badge), Non-Masking Rate (NM badge), Status
  badge, Actions (Login As, Rate modal, Balance modal, Edit)।
  Filter: search (name/username/email/phone)। Button: Add New SSP।
  Rate modal: Masking/Non-Masking Rate (BDT) *, Cancel/Save Rate।
  Balance modal: current SSP balance, my balance, Action Type
  (Transfer/Deduct), Amount (BDT), Cancel/Confirm। Pagination।
- Go `ResellerSubManage` + `ChildManageTable`: 🟡 column প্রায় সব
  (Name/Contact এক column-এ, username বন্ধনীতে), search, pagination,
  rate/recharge inline, Login As, বাড়তি Suspend/Activate।
  ❌ Edit page/link নেই, search-এ username নেই (backend name/email/phone),
  modal নেই, icon/badge design নেই, rate paisa-তে।

### SP-2. Create Sub Reseller (`sp/ssps/create`)
- পুরনো field: Full Name *, Username (optional, blank হলে email থেকে
  auto), Email *, Phone, Password * (min 6), Confirm Password *,
  Masking/Non-Masking Rate (BDT, default নিজের rate), Company/Brand Name;
  Cancel/Create SSP, Back to List।
- Go `ResellerSubCreate` + `ChildCreateForm`: 🟡 Name/Email/Phone/
  Password/rate (default নিজের) আছে। ❌ Username, Confirm Password,
  Company/Brand Name, Cancel/Back নেই; rate paisa।

### SP-3. Edit Sub Reseller (`sp/ssps/edit`)
- পুরনো: create-এর সব field + Password (blank = আগেরটা), Status
  (Active/Pending/Suspend), Login As SSP, Back to List, Cancel/Update SSP।
- Go: ❌ আলাদা edit page/handler নেই। শুধু inline rate, recharge,
  suspend/activate, login-as। Name/email/phone/username/company/password/
  pending status বদলানোর উপায় reseller panel-এ নেই।

### SP-4. Customers list (`sp/customers/index`)
- পুরনো: Downline Customers — direct + SSP-র under-এর customer দুটোই।
  Filter pill: All / Direct / Under Sub-Resellers (SSP) + search।
  Column: #, Customer/Username, Account Hierarchy (Direct badge /
  SSP: parent name badge), Contact, Balance, Rates (M/NM), Status,
  Actions (Login As সবার; Rate/Balance/Edit শুধু direct-এর)।
  Button: Add New Direct Customer। Pagination।
- Go `ResellerCustomerManage`: 🟡 শুধু direct customer, column/search/
  inline action আছে। ❌ SSP-র under-এর customer তালিকা, hierarchy
  column, filter pill নেই (backend `parent_id = actor` শুধু);
  Edit নেই; username search নেই।

### SP-5. Create Customer (`sp/customers/create`)
- পুরনো: Full Name *, Username (optional auto), Email *, Phone,
  Password *, Confirm Password *, Masking/Non-Masking Rate (default
  নিজের); Cancel/Create Customer, Back to List। (Company নেই।)
- Go: 🟡 SP-2-এর মতোই — ❌ Username, Confirm Password, Cancel/Back।

### SP-6. Edit Customer (`sp/customers/edit`)
- পুরনো: SP-3-এর মতো (company ছাড়া) + Status, Login As।
- Go: ❌ edit page নেই (SP-3-এর কারণ)।

### SP-7. Tariff Management (`sp/tariffs/index`)
- পুরনো: 4 summary card (My Buying Rate NM/M, My Wallet Balance,
  Sub-Resellers count, Direct Customers count); role tab count-সহ
  (All Downlines/Sub-Resellers/Customers); search + Clear; bulk toolbar
  (Multiple Tariff, N selected, Select All, Clear, Set Tariff for
  Selected + bulk modal); column: ☐, SL, Account/Name (@username),
  Role/Type badge, Non-Masking Rate & Margin (profit ↑/↓), Masking
  Rate & Margin, Balance, Status, Action (Set Tariff modal: buying
  rate warning, NM/M rate *, Cancel/Save); pagination।
- Go `ResellerTariffs`: 🟡 My Tariff card, BalanceLine, role select
  filter, search, column (SL/Account/Role/Balance/Masking+margin/
  Non-Masking+margin/Status/Action inline update), pagination।
  ❌ summary count card, tab count, ☐/bulk select+bulk update, modal,
  username, Clear; column order M আগে (পুরনো NM আগে); rate paisa।

### SP-8. Recharge Requests (`sp/recharges/index`)
- পুরনো: My Balance badge + Recharge My Account link; filter search
  (invoice/username/name/phone) + status + Filter/Reset; column:
  Invoice, Customer/User (@username | phone), Payment Method, Amount,
  Transaction Details/Proof (+ View Receipt attachment), Date, Status
  badge, Actions (Approve/Reject confirm dialog-সহ; processed হলে
  "Processed"); pagination।
- Go `ResellerRechargeRequests`: ✅ column প্রায় সব, search+status
  filter, approve/reject (pending-only, balance move transaction-এ),
  pagination, BalanceLine। 🟡 username/phone-এর বদলে email+role,
  confirm dialog নেই, Reset নেই। ❌ View Receipt (attachment) নেই,
  search username/phone ধরে না।

### SP-9. Recharge My Account (`sp/recharges/my-recharge`)
- পুরনো: "Recharge From Super Admin", current balance; Amount (BDT) *,
  Select Payment Gateway * (বাছলে Payment Details/instructions দেখায়),
  Transaction ID/Sender Number, Payment Receipt/Screenshot upload;
  Submit Recharge Request। পাশে My Recharge History: Invoice, Gateway,
  Amount, Date, Status।
- Go `ResellerMyRecharge`: 🟡 Amount (paisa), gateway select (manual/mock
  option বাড়তি), Transaction Details, history table সব column,
  pagination। ❌ gateway instructions display, receipt upload নেই;
  gateway বাধ্যতামূলক নয় (পুরনোতে *)। আসল payment হয় না (mock/manual
  pending request) — ইচ্ছাকৃত।

### SP-10. Payment Gateways list (`sp/gateways/index`)
- পুরনো column: #, Logo (image/wallet icon), Gateway Name (+instructions
  ছোট), Type badge (Manual/Mobile Banking বা Automated API),
  Fee/Charge %, Status badge, Actions (Edit, Delete confirm);
  Add Payment Gateway; empty state-এ Add Your First Gateway।
- Go `ResellerGateways`: 🟡 #, Name (+instructions), Type (driver +
  manual), Mode বাড়তি, Fee/Charge (paisa flat — পুরনো %), Status,
  Edit (inline expand)/Delete, Add Gateway, বাড়তি System Gateways
  read-only section। ❌ Logo column, delete confirm, empty-state button।

### SP-11. Add Gateway (`sp/gateways/create`)
- পুরনো field: Gateway Name *, Gateway Type * (Manual/Automated select),
  Transaction Charge/Fee (%), Status *, Gateway Logo/Icon upload,
  Customer Requirements (Sender Phone Required ☑, Screenshot Upload
  Allowed ☑), Payment Instructions & Account Details *; automated হলে
  API Namespace/Driver (PipraPay/SSLCommerz/Stripe), API Key/Store ID,
  Secret Key, API Base URL; Create Gateway, Back to List।
- Go `ResellerGatewayCreate` + `GatewayForm`: 🟡 Name, Type/Driver,
  Mode, Fee (paisa), Currency বাড়তি, Config Reference (env/vault নাম —
  secret value নয়, ইচ্ছাকৃত), Instructions, Active/Manual checkbox।
  ❌ Logo upload, phone_required, accept_img, charge %, Back/Cancel;
  API key/secret field ইচ্ছা করে নেই (secret browser-এ নয়)।

### SP-12. Edit Gateway (`sp/gateways/edit`)
- পুরনো: create-এর field-ই prefilled, Update।
- Go: 🟡 আলাদা page নয়, list-এ inline edit form (একই field, উপরের
  কমতিসহ)।

### SP-13. Live SMS Monitoring / Queue Monitor (`sp/queue-monitor/index`, ~3000 লাইন)
- পুরনো: LIVE pulse, reseller network scope, workers active, TPS,
  delivery rate, last synced; downline user selector; refresh
  2s/5s/10s/Pause + Refresh; hierarchy drill-down breadcrumb
  (Reseller → SSP → Customer → SMS Queue Details) + Reset; own traffic
  panel, KPI card, queue/customer-queue table, live dispatch stream,
  SMS cancel/retry action; data/inspect/customer-queue endpoint।
- Go `QueueMonitor`: ❌ শুধু status count card, jobs pending/reserved/
  failed, recent queued/failed table (নম্বর/Message/Status/সময়)।
  Live refresh, drill-down, TPS/worker/delivery, cancel/retry, inspect
  কিছুই নেই। সবচেয়ে বড় ঘাটতি।

### SP-14. Profit & Loss (`sp/reports/profit-loss`, ~900 লাইন)
- পুরনো: Export CSV + Print; quick range preset (Today/Yesterday/
  Last 7 Days/This Month/Last Month/All Time) + buying rate; filter
  From/To, Downline Account, Operator, Route Type + Reset; 6 KPI
  (Downline Sales, Cost to Admin, Net Profit, Profit Margin %,
  Recharges, Liability); Non-Masking/Masking route financials
  (Sales/Cost/Net Profit); daily financial flow chart; operator profit
  breakdown chart/table; top accounts table; export endpoint।
- Go `ProfitLoss`: 🟡 preset link (today/yesterday/last_7_days/
  last_month/this_month? — Go-তে this_month নেই, all_time আছে),
  total profit/cost line, table User/Messages/Segments/Cost/Profit।
  ❌ Export/Print, From/To + account/operator/route filter, KPI card,
  route breakdown, chart, margin %, recharges/liability।

### SP-15. SMS Traffic Reports (`sp/reports/index`, ~880 লাইন)
- পুরনো: Export CSV + Print; preset; 5 KPI (Total SMS Sent +
  recipients, Delivered SLA %, Failed + fail rate, Pending Queue,
  Total Charged); traffic trend chart; operator distribution chart;
  Telco SLA table (Operator, Total, Delivered, Failed, SLA %,
  Traffic Share, Total Cost); filter (Keyword/Number, Downline User,
  Operator, Delivery Status, Sender ID, From/To) + Reset/Apply/Export;
  detailed SMS traffic log table; export endpoint।
- Go `ResellerTraffic`: 🟡 preset+From/To filter, 6 summary card
  (Total/Delivered/Failed/Segments/Cost/SLA), Traffic by User table
  (#/User/Role/Count/Delivered/Failed/Segments/Share/SLA/Cost),
  Recent Messages (Date/User/Recipient/Preview/Segments/Cost/Status)।
  ❌ Export/Print, keyword/user/operator/status/sender filter, pending
  KPI, unique recipients, chart, operator table, detailed log column।

### SP-16. White Label Branding (`sp/white-label`)
- পুরনো field: Company/Brand Name, White Label Portal Title, Support
  Phone, Support Email, Custom Domain (CNAME/A badge + নির্দেশনা),
  Footer & Copyright Text, Custom Brand Logo upload + preview,
  Custom Favicon upload + preview; Save White-Label Branding।
- Go `WhiteLabel`: 🟡 Title, Logo (path/URL + upload + preview),
  Favicon (path/URL + upload + preview), Phone, Email, Custom Domain,
  Footer আছে। ❌ Company/Brand Name field নেই, label-এর বদলে
  placeholder, CNAME নির্দেশনা নেই।

### SP-17. Mail / SMTP Settings (`sp/mail-settings`)
- পুরনো: SMTP Host *, Port *, Username/Email *, Password *,
  Encryption (TLS/SSL/None), From Email *, From Name/Brand *;
  Save Mail Settings। পাশে Test SMTP Mail: Recipient Email
  (default নিজের), Send Test Mail Now (host না থাকলে disabled),
  Gmail App Password note।
- Go `MailSettings`: ✅ সব field + test mail form; password save থাকলে
  blank রাখা যায় (পুরনোতে prefilled — Go নিরাপদ)। 🟡 test recipient
  default খালি, host-ছাড়া disabled নয়, Gmail note নেই, live/log
  অবস্থা বাড়তি লেখা আছে।

## SSP panel (14 page, dashboard বাদে)

SSP-তে Sub Resellers অংশ নেই; বাকি page SP-র প্রায় হুবহু copy
(layout `layouts.ssp`, route `ssp.*`)। পার্থক্য ও Go অবস্থা:

### SSP-1. Customers list (`ssp/customers/index`)
- পুরনো: Customers List, Add New Customer, search; column #, Name/
  Username, Contact, Balance, Rates (M/NM), Status, Actions
  (Login As, Rate modal, Balance modal, Edit)। SP-র hierarchy/filter
  pill নেই (শুধু নিজের customer)।
- Go: 🟡 একই `ResellerCustomerManage` — SP-4-এর কমতি থেকে hierarchy
  অংশ বাদ; Edit/username-search/modal/icon কমতি একই।

### SSP-2. Create Customer (`ssp/customers/create`)
- পুরনো: SP-5-এর field-ই। Go: 🟡 একই form, একই কমতি
  (Username/Confirm/Cancel নেই)।

### SSP-3. Edit Customer (`ssp/customers/edit`)
- পুরনো: SP-6-এর মতো। Go: ❌ edit page নেই।

### SSP-4. Tariff Management (`ssp/tariffs/index`)
- পুরনো: 3 summary card (Buying Rate, Wallet Balance, Total
  Customers), Customer Tariff Management, search+Clear, bulk toolbar,
  SP-7-এর column/modal (role tab নেই)।
- Go: 🟡 একই `ResellerTariffs` (SSP-তে role filter-এ শুধু Customers);
  bulk/count/modal/username কমতি একই।

### SSP-5. Recharge Requests (`ssp/recharges/index`)
- পুরনো: SP-8-এর মতো (নিজের customer-দের request)। Go: ✅/🟡 SP-8-এর
  মতোই, receipt/confirm কমতি একই।

### SSP-6. Recharge My Account (`ssp/recharges/my-recharge`)
- পুরনো: SP-9-এর মতো, তবে parent SP-র gateway থেকে recharge।
- Go: 🟡 একই page; handler SSP request parent SP-র কাছে পাঠায়,
  parent-এর gateway দেখায় — ✅ isolation; instructions/receipt কমতি একই।

### SSP-7/8/9. Gateways list / Add / Edit (`ssp/gateways/*`)
- পুরনো: SP-10/11/12-এর মতো। Go: 🟡 একই page/form, একই কমতি।

### SSP-10. Live SMS Monitoring (`ssp/queue-monitor/index`)
- পুরনো: SP-13-এর মতো, বাড়তি action route: cancel-sms,
  cancel-customer-pending, retry-sms, retry-customer-failed,
  cancel-campaign (SP-তে শুধু sms cancel/retry)।
- Go: ❌ SP-13-এর মতোই শুধু count + recent table; কোনো action নেই।

### SSP-11. Profit & Loss (`ssp/reports/profit-loss`)
- পুরনো: SP-14-এর মতো (নিজের customer scope)। Go: 🟡 একই
  `ProfitLoss`, একই কমতি।

### SSP-12. SMS Traffic Reports (`ssp/reports/index`)
- পুরনো: SP-15-এর মতো। Go: 🟡 একই `ResellerTraffic`, একই কমতি।

### SSP-13. White Label Branding (`ssp/white-label`)
- পুরনো: SP-16-এর মতো। Go: 🟡 একই page, Company field কমতি একই।

### SSP-14. Mail / SMTP Settings (`ssp/mail-settings`)
- পুরনো: SP-17-এর মতো। Go: ✅/🟡 একই page।

## Sidebar / User Portal link

- পুরনো SP menu: Dashboard, Sub Resellers (Create/Manage), Manage
  Customers (Create/Manage), Tariff Management, Recharge Payments
  (Requests/My Account), Payment Gateways (Add/Manage), Live SMS
  Monitoring (LIVE), Reports (Profit & Loss/SMS Traffic), Settings
  (White Label/Mail), Send SMS (User Portal, নতুন tab)।
- পুরনো SSP menu: Sub Resellers বাদে একই।
- Go: 🟡 page গুলো আছে (`/reseller/sub-resellers[/create]`,
  `/reseller/customers[/create]`, `/reseller/tariffs`,
  `/reseller/recharge-requests`, `/reseller/my-recharge`,
  `/reseller/gateways[/create]`, queue, `/reseller/profit-loss`,
  `/reseller/traffic-reports`, white-label, mail-settings) — কিন্তু
  Layout.tsx এই কাজে ছোঁয়া নিষেধ, তাই menu নাম/icon/LIVE badge/
  User Portal link হুবহু কিনা যাচাই বাকি।

## Route wiring (নতুন route লাগবে এমন ঘাটতি)

Edit page, SP hierarchy customer, tariff bulk, gateway logo/requirements,
recharge receipt, queue action/drill-down, report export — এগুলো বানালে
নতুন route লাগবে; routes/web.go এই কাজে ছোঁয়া হয়নি, snippet parent-কে
report-এ দেওয়া হবে কাজ শেষ হলে।

## ইচ্ছা করে বানানো হয়নি / সিদ্ধান্ত লাগবে

1. Gateway API key/secret value field — secret browser-এ নয়, শুধু
   config reference (env/vault নাম)।
2. SMTP password prefilled দেখানো — Go-তে blank = আগেরটা।
3. আসল payment/SMS — recharge request mock/manual pending, queue
   action-এ আসল SMS cancel/retry wiring আলাদা সিদ্ধান্ত।
4. টাকা paisa বনাম BDT দশমিক (rate 4 decimal) — হুবহু করতে হলে
   পুরো app-এর money format বদলাতে হবে, শুধু reseller নয়।
5. Charge % বনাম flat paisa — gateway fee-র হিসাব বদলায়, সিদ্ধান্ত লাগবে।

## যাচাই অবস্থা

- এই checklist plain file-read দিয়ে তৈরি (31 page + 2 sidebar +
  routes)। Code edit/build/test এই ধাপে চালানো হয়নি — কারণ report-এ।
