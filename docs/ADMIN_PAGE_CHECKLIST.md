# Admin Page Checklist — পুরনো PHP admin panel বনাম Go

Sophia-র নির্দেশ (2026-12-18): পুরনো admin panel-এ যা যা আছে সেগুলাই রাখতে হবে,
প্রতিটা page check করে, design-ও check করে।

- পুরনো: `php-source/resources/views/admin/**` (104টি blade ফাইল: page + datas
  partial + modal/component), `routes/admin.php`,
  `layouts/admin/**` (sidebar/header/footer/css)।
- নতুন: Go work tree-র `resources/js/pages/Admin*.tsx` +
  `components/{WebsiteAdmin,AdminSenderIdForm,AdminCampaignGroupForm,RolePermissionForm}.tsx`
  + `handlers/adminpanel|billing|settings|notifications|queuemonitor`।
- চিহ্ন: ✅ মিলেছে · 🟡 আংশিক/নাম বদলে আছে · ❌ কম আছে (কারণসহ)।
- টাকার অঙ্ক Go-তে paisa-তে (100 paisa = ৳1) — পুরনো BDT দশমিকের বদলে;
  label-এ paisa লেখা আছে যাতে ভুল না হয়।

## Design (sidebar/header/card/table/button)

পুরনো (`public/assets/css/style.css` + `custom.css`):
- Sidebar: fixed কালো (`#000`), 300px, logo নিচে `rgba(69,74,84,.4)` border,
  menu লেখা সাদা, hover/active background primary নীল `#4876FF`, radius 4px।
- Content background `#ecf1f9`, font Roboto/Inter/Manrope।
- Card: সাদা, shadow, page-header card-এ উপরে 3px `#4876FF` border, radius 12px।
- Primary button (`.theme-btn`): `#4876FF`, সাদা লেখা, radius 6px, padding 10px।
- Table head হালকা নীলচে, action link নীল/লাল।

Go যাচাই ও ঠিক করা:
- ✅ Layout আগেই: কালো 300px sidebar, সাদা menu, hover/active `#4876FF`,
  content `#ecf1f9`, সাদা card (`cardClass`), primary button `#4876FF`
  (`buttonClass`), input focus border `#4876FF`।
- ✅ এই কাজে ঠিক: admin page গুলোর সবুজ (emerald) action link → `#4876FF`,
  table head `slate-50` → `#f3f7ff` (পুরনো `--clr-white3`), `app.css`-এ
  table head/row-hover legacy style যোগ।
- 🟡 Header: পুরনোতে View Website, gateway balance pill, language switch,
  notification dropdown (Mark all Read/View all), profile dropdown
  (Clear cache/My Profile/Logout)। Go header-এ balance, notification icon,
  profile link, Logout আছে; View Website/language/Clear cache নেই
  (Layout.tsx এই কাজে ছোঁয়া নিষেধ ছিল — আলাদা কাজে করতে হবে)।
- 🟡 Sidebar menu নাম পুরনোর সঙ্গে মিলিয়ে রাখা (Subscription Orders,
  Recharge Payments, Tariff Management, Resellers (SP)…), তবে group heading
  বাড়তি আছে এবং কিছু link-এর route এখনো wiring বাকি (নিচে route তালিকা)।

## Page অনুযায়ী

### 1. Dashboard (`admin/dashboard/index`, customer-datas)
- পুরনো: SMS Gateways Live Balances card, তারিখ preset (Today/Yesterday/
  7 Days/This Month/All Time) + Refresh, Sms history statistics chart,
  SMS Report, New Registered Customers table (SL, Image, Name, Email,
  Plan (Duration), Expire Date), All Gateways → link।
- Go: `Admin.tsx` — এই কাজে ছোঁয়া নিষেধ (আলাদা কাজ চলছে)। 🟡 যাচাই বাকি।

### 2. Users list (`admin/users/index` + datas + buttons)
- পুরনো column: ☐, SL., Image, Name / Username, Phone, E-mail, Reseller,
  Tariff/Rates, Balance, Created At, Action (View Details, Login As, Edit,
  Delete, Recharge, Tariff)। Button: Add New (SP/SSP/Customer/Staff),
  Recharge Balance, multi-delete। Filter: search, role (?users=sp/ssp/user/
  admin), low_balance।
- Go `AdminUsers`: ✅ সব column (এই কাজে SL/Image/Name-Username/Reseller/
  Tariff-Rates/Created At/Action যোগ), ☐+Delete Selected, Recharge/Tariff/
  Assign Plan modal (পুরনো recharge-modal/tariff-modal/assign-plan-modal-এর
  সব field: target, add/deduct, amount, payment method, TrxID, note;
  NM/M rate; plan, validity days, update-rates, add-balance, note),
  search/role/status/low-balance/date filter।
- ❌ Login As: admin route নেই (reseller login-as আছে)। Route snippet report-এ।

### 3. User create (`admin/users/create?users=sp|ssp|user|admin`)
- পুরনো field: Name, Username, E-mail, Phone, Masking/Non-Masking Rate,
  Parent Reseller (SP/SSP), Company/Brand Name, White Label Title, Image,
  Role, Initial Balance, Low balance alert, Status (Active/Pending/Suspend),
  Allow Api? (Yes/No), Password, Confirm password, Address, Notes; Save/Cancel।
- Go `AdminUserCreate`: ✅ সব field (এই কাজে White Label Title, Image path,
  Initial Balance, Low balance alert, Address, Notes যোগ + backend wiring;
  initial balance ledger row-সহ)। 🟡 Image file upload নয়, path/URL।
  Rate paisa-তে।

### 4. User edit (`admin/users/edit`)
- পুরনো: create-এর সব field + Balance, New Password/Confirm; Update/Cancel।
- Go `AdminUserEdit`: ✅ সব (এই কাজে White Label/Image/Balance read-only/
  Low balance/Address/Notes যোগ), বাড়তি per-user permission grid + tariff
  form। 🟡 Balance এখানে বদলানো যায় না (recharge ledger দিয়ে — ইচ্ছাকৃত)।

### 5. User show (`admin/users/show`)
- পুরনো: Customer Overview, balance, Client ID/Secret copy, Recharge Balance,
  Set Tariff, Whitelisted IPs, tab: Sender IDs (SL., Sender ID, Type,
  SMS Gateway, Custom Rate, Status), Profit & Loss, Recent SMS
  (SL., Recipient, Sender ID, Gateway, Parts/Charge, Status, Date & Time),
  Subscriptions (Invoice No., Plan, Price, Total SMS, Expires, Status,
  Subscribed At), Recharges (Invoice No., Amount, Payment Gateway, Status, Date)।
- Go `AdminUserShow`: ✅ Overview/downline, Sender IDs table (এই কাজে পুরনো
  column-এ), Subscriptions/Recharges/Whitelisted IPs section (এই কাজে যোগ),
  Transactions/Recent SMS/Campaigns।
- 🟡 Client ID/Secret copy button ও Profit & Loss tab নেই; Recharge/Set
  Tariff button users list modal-এ আছে, show page-এ নেই।

### 6. Tariff Management (`admin/tariffs/index`)
- পুরনো column: ☐, SL, Account/User, Role/Type, Parent Reseller,
  Non-Masking Tariff, Masking Tariff, Wallet Balance, Status, Action
  (Set Tariff)। Filter: role tab (Customers/SP/SSP counts), search।
  Bulk: Set Tariff for Selected Accounts (NM/M rate, Select All/Clear/Apply)।
- Go `AdminTariffs`: ✅ সব column (এই কাজে ☐/SL/Parent/Wallet/Status/Action
  যোগ), selected bulk (ids backend আগেই ছিল), role-scope bulk, search/role/
  status filter, role tab link। 🟡 tab-এ count নেই।

### 7. Recharges (`admin/recharges/index|show|print` + datas)
- পুরনো column: SL., User, Invoice No., Payment Gateway, Recharge Time,
  Amount, Status, Action (View, Print Invoice, Approve, Cancel)।
  Button: Recharge Reseller/User। Filter: search। Show/print: invoice table
  + File Preview (attachment)।
- Go `AdminBilling` (recharges+subscribers এক page-এ): ✅ সব column (এই কাজে
  SL/Payment Gateway/Recharge Time/Action যোগ), search/status filter
  (backend যোগ), Recharge button, View/Print/Approve/Cancel।
- 🟡 আলাদা Recharges page নয়, Billing page-এর section; show/print আলাদা
  route-এ আছে (`/admin/billing/recharges/{id}` + `/print`)।

### 8. Subscribers (`admin/subscribers/index|show|print` + datas)
- পুরনো column: SL., Invoice No., User, Plan name, Payment Method, Price,
  Total SMS, Will Expire, Subscribe At, Status, Action (View, Print Invoice,
  Approve, Cancel)। Filter: search।
- Go: ✅ সব column (এই কাজে যোগ), View/Print/Approve। 🟡 Cancel (reject)
  subscriber-এর জন্য backend route নেই — recharge-এর আছে।

### 9. Sender IDs (`admin/senderids/index|create|edit` + datas)
- পুরনো column: ☐, SL., Customer Name, Customer Phone, Sender Id,
  Assigned Gateway, Type, Status, Action (Assigned Users, Edit, Delete)।
  Filter: search, gateway (All/Unassigned + counts), usage (Unused/In Use),
  type, status, per_page 20/50/100। Modal: Change/Bulk Assign Gateway,
  Assign/Bulk Assign Customer, Assigned Customers table
  (#, Customer, Phone/Email, Assigned Gateway, Status)।
  Create/edit field: Select Customer (Optional), Sender Id, Type
  (Masking/Non-Masking), SMS Gateway, Status (Active/Deactive); Save/Reset/Update।
- Go `AdminSenderIds` + form: ✅ column (SL এই কাজে), search/status/type/
  gateway/per_page filter (per_page এই কাজে), bulk assign gateway/user,
  delete-selected, Edit/Approve/Reject/Delete, create/edit সব field।
- 🟡 usage (Unused/In Use) filter ও Assigned Users modal নেই — Go-তে
  sender_id-র user_id NOT NULL, তাই "unused" sender থাকে না (customer
  বাধ্যতামূলক)। Gateway filter-এ count নেই।

### 10. Customer SMS Gateways (`admin/customer-sms-gateways/*`)
- পুরনো: senderids-এরই পুরনো রূপ (Customer Name/Phone, Sender Id, Type,
  Status, Action; create/edit: customer, sender, type, status)।
- Go: 🟡 আলাদা page নেই; Sender IDs page-ই একই data-র superset
  (gateway column বাড়তি)। Route-ও নেই।

### 11. IP Whitelist (`admin/senderips/index`)
- পুরনো column: ☐, SL, Customer/User, Whitelisted IP/Subnet, Note/Purpose,
  Added Date, Status, Action। Filter: search, user, status; Reset।
  Modal field: Select Customer/User *, IP Address/Subnet (CIDR) *,
  Note/Purpose (Optional); Whitelist IP For User / Save Whitelist / Cancel।
- Go `AdminSenderIps`: ✅ সব column (এই কাজে SL/Customer/Added Date/Action),
  search/user/status filter (user এই কাজে), create form সব field,
  toggle-status, delete, delete-selected।

### 12. Campaign Groups (`admin/campaigns/index|create|edit` + datas)
- পুরনো column: ☐, SL., Campaign Name, Number, Total Numbers, Description,
  Status, Action (Edit/Delete)। Filter: search। Button: Create New,
  multi-delete, numbers-list modal।
  Create/edit: Campaign Name, Status (Active/Deactive), Numbers List,
  Campaign Description; Save/Cancel/Manage List।
- Go `AdminCampaignGroups` + `AdminCampaignGroupForm`: ✅ সব column (SL এই
  কাজে; Customer column বাড়তি), search/status filter, delete-selected,
  numbers expand (modal-এর বদলে details), create/edit সব field
  (Customer optional বাড়তি)।

### 13. Campaign Requests (`admin/campaigns_sms/index` + datas)
- পুরনো column: SL., User, Campaign, Senderid ID, Number, Contents,
  Created At, Status, Action (Approve/Cancel)। Filter: search।
- Go `AdminCampaignRequests`: ✅ সব column (SL এই কাজে), search/status/source
  filter, Approve/Hold/Cancel, delete-selected।

### 14. SMS Gateways (`admin/sms-gateways/index|create|edit` + datas)
- পুরনো column: ☐, SL., Name, Gateway Type, Priority,
  Purchase Rate (NM/M), Live Balance, Status, Action (Edit/Delete,
  balance refresh)। Filter: search। Button: Add New, Check Live Balances,
  multi-delete। Create/edit: Gateway Name, Gateway Priority, Gateway Type,
  Status, Non-Masking/Masking Purchase Rate (BDT), params (type অনুযায়ী);
  Reset/Save।
- Go `AdminSmsGateways`: ✅ সব column (এই কাজে SL/Gateway Type/Purchase Rate/
  Live Balance/Action), search (এই কাজে, client-side), Check Live Balances
  (এই কাজে, `/balances/all` wiring), per-gateway Balance check, toggle,
  delete, delete-selected, create/edit field (driver/namespace/params JSON
  বাড়তি; credential শুধু `env:` reference — secret নয়)।
- 🟡 Create/edit আলাদা page নয়, একই page-এ form; rate paisa-তে।

### 15. Gateway Types (`admin/gateways-types/index|edit` + datas; create ভাঙা)
- পুরনো column: SL., Name, Status, Created At, Action (Edit/Delete)।
  Filter: search। Create modal: Name, Driver, Status, Label[]/Input Name[]
  repeatable row (Add new row); Reset/Save।
  (পুরনো `create.blade.php` ভুল করে campaign form-এর copy।)
- Go `AdminGatewayTypes`: ✅ column (এই কাজে SL/Created At/Action), search
  (এই কাজে backend+form), create/edit (name/driver/namespace/inputs JSON/
  status), delete, delete-selected।
- 🟡 Label/Input repeatable row-এর বদলে inputs JSON textarea।

### 16. Plans (`admin/plans/index|create|edit` + buttons)
- পুরনো: card list (title, price/duration, SMS, Masking/Non-Masking Rate,
  features, status toggle, Edit/Delete), Add new plan, Plans List/Manage
  Plans। Create/edit: Title, Price, Masking/Non-Masking Sms Rate, Total SMS,
  Allow Api? (Yes/No), Duration (Weekly/15 Days/Monthly/3-Monthly/6-Monthly/
  Yearly), Status (Active/Deactive), Add New Features (repeatable); Save/Cancel।
- Go `AdminPlans`: ✅ সব field (15 Days এই কাজে backend+option যোগ),
  Allow Api?/Features column (এই কাজে), status toggle, edit, delete,
  delete-selected। 🟡 Card-এর বদলে table; features repeatable row-এর বদলে
  প্রতি লাইনে একটি textarea; price/rate paisa-তে।

### 17. Currencies (`admin/currencies/index|create|edit` + datas)
- পুরনো column: SL., Name, Code, Symbol, Status, Default, Action
  (Edit/Make Default)। Filter: search। Button: Add Currency।
  Field: Name, Code, Symbol, Position (left/right), Status; Reset/Save/View List।
- Go `AdminCurrencies`: ✅ সব column (এই কাজে SL/Default/Action; Rate বাড়তি),
  search, create/edit সব field, Make Default, delete।

### 18. Roles (`admin/roles/index|create|edit`)
- পুরনো: Roles List (card, Add New Role, Edit Role); create/edit: Role Name,
  Role Permissions checkbox grid, Select All; Reset/Save।
- Go `AdminRoles` + `RolePermissionForm`: ✅ list (SL এই কাজে; Users/
  Permissions/Source বাড়তি), create/edit name+permission grid+Select All,
  delete (custom, user না থাকলে), reset-to-default। 🟡 Display Label বাড়তি field।

### 19. Permissions (`admin/permissions/index`)
- পুরনো: Assigned Role / Assign Role To User — User select, Role select;
  Reset/Save।
- Go `AdminPermissions`: ✅ একই form (label/placeholder এই কাজে পুরনোর মতো,
  Reset যোগ), বাড়তি Permission→Assigned Roles table।

### 20. General Settings (`admin/settings/general/index`)
- পুরনো field: Title, E-mail, Phone, Copyright, Developed By,
  Footer Description, Favicon, Frontend Logo, Backend Logo; Update।
- Go `AdminSettings` (general section): ✅ সব field (label এই কাজে পুরনোর
  মতো, Footer Description textarea), logo/favicon/front-logo upload+path।

### 21. SMS Settings (`admin/settings/sms-settings/index`)
- পুরনো: ৪টি character-per-SMS field (পুরো labelসহ); Update।
- Go: ✅ ৪টিই, label এই কাজে পুরনোর হুবহু।

### 22. Notice Alert (`admin/settings/notice/index`)
- পুরনো: Notice Title, Status (Active/Deactive), Notice Description; Update।
- Go: ✅ সব (Status checkbox → Active/Deactive select এই কাজে)।

### 23. Payment Gateways (`admin/settings/gateways/index`)
- পুরনো: gateway অনুযায়ী tab; field: Gateway Image, Gateway Name,
  Gateway Charge, Gateway Currency, credential data[], Gateway Mode
  (Sandbox/Live), Status, Is Manual, Accept Image, manual Label[]/
  Required-Optional[], Instructions; Add new row, Save।
- Go `Gateways.tsx` (`/gateways`, shared page): 🟡 Name/Driver/Mode/Charge/
  Owner column + create form (name/driver/mode/charge/credential env-var
  নাম)। ❌ Image, Currency, Is Manual, Accept Image, manual field rows,
  Instructions, edit form নেই। Credential value কখনো নয় (env reference)।
  Shared user/reseller file বলে এই কাজে ছোঁয়া হয়নি।

### 24. Cron Jobs (`admin/settings/cron-jobs/index`)
- পুরনো: ৩টি card — SMS status check / Schedule message / Low balance
  notify; প্রতিটিতে copy-able cron URL + বর্ণনা।
- Go `AdminCronJobs`: ✅ ৩টি পুরনো card হুবহু title/বর্ণনা + Copy button
  (এই কাজে), বাড়তি Go command তালিকা। 🟡 URL-এর বদলে Go command নাম
  (scheduler systemd-তে চলে, HTTP cron নয়)।

### 25. System Settings (`admin/settings/system/index`) — ইচ্ছা করে বানানো হয়নি
- পুরনো: .env rewrite form (APP_NAME/APP_KEY/APP_DEBUG/APP_URL, mail,
  cache/queue/session/redis, storage AWS/Wasabi key, timezone…)।
- ❌ ইচ্ছা করে নেই: .env/secret browser form দিয়ে বদলানো নিরাপত্তা ঝুঁকি;
  Go-তে config server-side env দিয়ে হয়। `/admin/system-settings` →
  `/admin/settings` redirect আছে। Sophia চাইলে secret ছাড়া read-only
  version করা যাবে।

### 26. Website — Manage Pages (`admin/website-setting/manage-pages`)
- পুরনো: ~৮০ field, section tab (Slider, About, Mission, Vision, Blog,
  Features, Contact, Access, Service, FAQs, Client, Pricing, About/Contact/
  Terms/Privacy/Refund page, Socials, Body Image); Update।
- Go `AdminSettings` manage-pages section: 🟡 একই data JSON textarea হিসেবে
  edit হয় (import করা structure হুবহু থাকে), section-wise field form নেই।
  ❌ Field-by-field form বাকি (বড় কাজ, আলাদা করে করা উচিত)।

### 27. Blogs (`website-setting/blogs/index|create|edit` + datas)
- পুরনো column: ☐, SL., Image, Title, Status, Action (Edit/Delete/Comment)।
  Filter: search। Button: Create New, multi-delete।
  Field: Title, Status, Image, Description, Tags[], SEO Meta Title/
  Description; Save/Update/Cancel/Blog List।
- Go `AdminBlogs/Create/Edit` (WebsiteAdmin): ✅ column (এই কাজে SL/Image,
  Comment action), search/status filter, delete-selected, field সব
  (Tags/Meta এই কাজে যোগ + DB column migration)। 🟡 Image path/URL, upload নয়;
  Slug/Sort Order বাড়তি।

### 28. Blog Comments (`website-setting/blogs/comments/index` + datas)
- পুরনো column: ☐, SL., Name, Email, Comment, Action (Delete)।
  Filter: search, multi-delete।
- Go `AdminComments`: ✅ সব column (এই কাজে SL/Name/Email আলাদা; Blog/Status
  বাড়তি), search/status/blog filter, Approve/Unapprove, delete,
  delete-selected।

### 29. FAQs (`website-setting/faqs/*`)
- পুরনো column: ☐, SL., Question, Status, Action (Edit/Delete/View Details
  modal: Question/Answer/Status)। Field: Question, Status (Active/InActive),
  Answer; Save/Update/View List/Cancel।
- Go: ✅ column (SL/Image বাড়তি), View Details (এই কাজে), field সব।

### 30. Services (`website-setting/services/*`)
- পুরনো column: ☐, SL., Image, Title, Description, Status, Action।
  Field: Title, Image, Status, Description।
- Go: ✅ সব (SL/Image এই কাজে)।

### 31. Testimonials (`website-setting/testimonials/*`)
- পুরনো column: ☐, SL., Satisfy About, Stars, Client Name, Client Image,
  Action। Field: Satisfy About, Stars (1–5), Client Name, Client Image,
  Review; Save/Update/View List/Cancel।
- Go: ✅ সব (Satisfy About/Stars column+field এই কাজে যোগ + DB column)।

### 32. Newsletters (`website-setting/newsletters/index` + datas)
- পুরনো column: ☐, SL., Email, Create At, Action (Delete)। Filter: search,
  multi-delete।
- Go `AdminNewsletters`: ✅ সব (SL/Create At এই কাজে; Status বাড়তি)।

### 33. Notifications (`admin/notifications/index` + datas)
- পুরনো column: SL, Message, Created At, Read At, Action (View)।
  Filter: Today/Last 7 Days/Last 15 Days/Last Month/Last Year।
- Go `AdminNotifications`: ✅ সব column (এই কাজে SL/Read At/Action),
  range filter (label এই কাজে), Mark all read বাড়তি। 🟡 User column বাড়তি।

### 34. SMS Inbox (`admin/inbox/index`)
- পুরনো column: Status, From (Mobile), To (Sender ID/Number), Matched User,
  Message Content, Gateway, Received At, Action। Filter: search, status
  (All/Unread/Read), date। Button: Sync Gateway, Mark All Read, Refresh,
  Filter; sync modal: MSISDN/Virtual Number, Incoming API Password (Optional)।
- Go `AdminInbox`: ✅ সব column (এই কাজে Status/Matched User/Gateway),
  search/status/date filter, Mark All Read, Sync Gateway, per-row read/delete।
- 🟡 Sync modal-এর MSISDN/password field নেই (gateway config server-side;
  password browser-এ নেওয়া হয় না)।

### 35. Queue Monitor (`admin/queue-monitor/index`, 2723 লাইন)
- পুরনো: Live SMS Monitoring (NOC) — Global Queue Statistics, Throughput
  (TPS), Active Queues table (Queue Name, State, Ready, In-Flight, Total,
  Consumers, Memory, Actions/Purge), Operator Distribution, Worker Health
  table, Hierarchical Queue Matrix (Account, Level, Active Customers,
  Pending, Processing, Today Total, Delivery Rate, Wallet, Action/
  Drill-Down), Provider/Route/Campaign traffic table, Customer Queue
  Details, Live Dispatch Stream (ID/Time, Recipient, Sender/Route, Content,
  Parts/Cost, Gateway, Status, Response Code, Action Cancel/Retry),
  refresh 2s/5s/10s, Pause, Restart Worker Pool, Retry All/Flush।
- Go `AdminQueue`: 🟡 এই কাজে যোগ: 2s/5s/10s auto-refresh, Pause, Refresh
  Now, Retry All Failed, Flush Failed, queue table + Purge, dispatch stream
  (Time/User-Sender/Recipient/Content/Status/Cancel/Retry), status counts।
- ❌ TPS chart, operator distribution, worker health, hierarchy matrix,
  provider/route/campaign breakdown, Restart Worker Pool নেই
  (backend data-ও নেই; আলাদা বড় কাজ)।

### 36. Reports — Quick/Group/Campaigns SMS (`admin/reports/*/index` + datas)
- পুরনো column (25টি): SL., User Name, (Group/Campaign), Recipient Number,
  Content, Caller ID, SMS Type, SMS Count, Cost, Previous Balance,
  Next Balance, Status, Failure Reason, Operator, Channel, Submit Time,
  Delivery Time, Tariff, API User, Source IP, Request ID, Server TxnId,
  Gateway Response Code, Infozillion Response, Gateway TxnId।
  Filter: search; content modal।
- Go `ReportNamed` (shared user/reseller/admin page): 🟡 row-তে id, user_id,
  campaign_id, sender, recipient, body, encoding, segments, cost_paisa,
  status, created_at + summary card + export route। ❌ বাকি column
  (balance before/after, operator, channel, tariff, IP, txn id, gateway
  response) ও search/filter UI নেই। Shared file বলে এই কাজে ছোঁয়া হয়নি;
  backend row বাড়ালে user/reseller report-ও বদলাবে — আলাদা সিদ্ধান্ত লাগবে।

### 37. Reports — Subscriptions/Recharges/Transactions
- পুরনো: Subscribers (SL., Invoice No., Customer/User, Plan name,
  Payment Method, Price, Total SMS, Will Expire, Subscribe At, Status),
  Recharges (SL., User, Invoice No., Payment Gateway, Recharge Time,
  Amount, Status), Transactions (SL., User, Invoice No., Payment Gateway,
  Reason, Created At, Amount); search filter।
- Go: 🟡 ReportNamed row-তে মূল field আছে (invoice/plan/price/total_sms/
  expire/status; invoice/amount/status; type/amount/balance_after/reference)
  + export। ❌ Payment Gateway/Reason column ও search UI নেই (উপরের কারণ)।

### 38. Advanced Analytics (`admin/reports/advanced`)
- পুরনো: date preset, filter (Keyword, User, Operator, Delivery Status,
  Sender ID, From/To Date), trend chart, operator distribution + SLA table
  (Operator, Total, Delivered, Failed, SLA %, Traffic Share, Revenue),
  SMS Traffic Log (21 column), Print/Apply Filters/Reset।
- Go: 🟡 `/admin/reports/advanced` ReportNamed-এ যায় (summary+row)।
  ❌ Filter UI, chart, SLA table, Print নেই।

### 39. Profit & Loss (`admin/reports/profit-loss`)
- পুরনো: filter (date preset, From/To, Account, Operator, Route Type),
  Non-Masking/Masking financial card, daily flow chart, operator profit,
  Top Accounts table (User/Reseller, Role, SMS Sent, Masking/Non, Gross
  Revenue, Gateway Cost, Net Profit, Margin %, Balance, Action Login As/
  Manage Rates), Gateway table (Gateway, Driver, Purchase Rates, SMS
  Routed, Revenue, Cost, Profit, Margin, Edit Rate), Operator table; Print।
- Go: 🟡 `/reseller/profit-loss` page (User, Messages, Segments, Cost,
  Profit) admin-ও দেখে; admin route redirect। ❌ পুরনো breakdown/filter/
  chart নেই। Reseller file বলে এই কাজে ছোঁয়া হয়নি।

### 40. Profile (`admin/profile/index`)
- পুরনো: Name, Username, Email, Profile Picture, Current/New/Confirm
  Password; Save Changes।
- Go `Profile.tsx` (shared): 🟡 Name/Email/Phone/Company/Image upload/
  currency/Current+New password। ❌ Username field ও Confirm password নেই।
  Shared user file বলে এই কাজে ছোঁয়া হয়নি।

### 41. Modal/component (`admin/components/*`)
- Approve/Reject modal (notes), multi-delete modal (Are You Sure?/Yes,
  Delete It!), numbers-list modal: Go-তে confirm() + inline expand দিয়ে
  একই কাজ হয়। 🟡 Approve/Reject-এ notes field নেই।

### Go-তে বাড়তি page (পুরনোতে নেই)
- `AdminTickets` (Support Tickets), `AdminContactMessages`,
  `AdminCampaigns` (সব campaign), `AdminCms` (combined CMS form),
  `AdminQueue` stats — পুরনো sidebar-এ না থাকলেও কাজের; রাখা হয়েছে।
  Tickets/Contact-এ এই কাজে SL + বাড়তি column যোগ হয়েছে।

## Route wiring

এই কাজ শুরুর সময় users create/show, sender-ids, campaign-groups/requests,
roles/permissions, website CRUD-এর handler+page তৈরি থাকলেও route ছিল না;
কাজ চলাকালীন সমান্তরাল কাজে routes/web.go-তে সেগুলো wiring হয়ে গেছে
(যাচাই: 2026-12-18, `/admin/users/create`, `/admin/sender-ids`,
`/admin/campaign-groups`, `/admin/blogs`, `/admin/roles/create`,
`/admin/permissions` ইত্যাদি আছে)।
বাকি route: admin users Login As (`GET /admin/users/{user}/login-as`),
subscriber reject (`POST /admin/billing/subscribes/{subscribe}/reject`)।

## ইচ্ছা করে বানানো হয়নি

1. System Settings .env form — secret/config browser দিয়ে বদলানো ঝুঁকি (উপরে #25)।
2. `/clear-all` (header Clear cache) — পুরো cache flush button admin UI-তে
   রাখা হয়নি; দরকার হলে server-side command দিয়ে হবে।
3. Inbox sync modal-এর gateway password field — credential browser-এ নয়।
4. Payment gateway credential value field — শুধু env-var reference।
