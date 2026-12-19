# Customer (User) Panel — Page-by-Page Checklist

Reference: পুরনো PHP `resources/views/users/**`, `layouts/users/**`, `routes/user.php`।
Go: `hidden_files/work/resources/js/pages/*.tsx` (+ `SendFields.tsx`, `components/Layout.tsx`)।
Dashboard বাদ (আলাদা কাজ চলছে)। মোট **৩৯টি page/view** যাচাই করা হয়েছে।
চিহ্ন: ✅ মিলেছে · ⚠️ আংশিক/কম আছে · ❌ নেই/ভিন্ন জিনিস।
প্রথম pass read-only যাচাই ছিল; **দ্বিতীয় pass-এ (2026-12-18) ঘাটতিগুলো code-এ পূরণ করা হয়েছে** — নিচের অবস্থা সেই অনুযায়ী হালনাগাদ। নতুন route snippet integrator-এর জন্য report-এ (campaign-lists CRUD + payments checkout page); route যোগ না হওয়া পর্যন্ত ওই দুই জায়গার form/page 404 দেবে, বাকি সব বিদ্যমান route-এই চলে।

## Sidebar / Layout (design)
- PHP: কালো sidebar, logo, Font Awesome icon; মেনু — Dashboard, Quick/Group/Bulk SMS, SMS Inbox (unread badge), Sender IDs, Templates, My Tariff & Rates, Recharge Payments, Manage Campaigns (Create/Manage), Contacts Book (Manage Groups/Create/Bulk/Manage Contacts), Live SMS Monitoring (LIVE badge), Reports (Expense/Analytics/Quick/Group/Campaigns/Subscriptions/Recharges/Transactions), Support Tickets, Developer Options (Api Key & Secret/IP Whitelist/API Documentation)।
- Go `Layout.tsx`: কালো sidebar, সাদা header, stroke icon, একই মেনু-ক্রম প্রায় হুবহু ✅। বাড়তি: Messages, All SMS Reports, Notifications, API Keys, My Profile (PHP-তে header/profile থেকে)। কম: Inbox unread badge ও LIVE badge sidebar-এ নেই ⚠️ (Layout.tsx এই pass-এ ছোঁয়া নিষেধ ছিল)।
- Page-level design: Inbox/Tariff/Queue/Tickets/Reports-এ এখন KPI card, badge, gradient header আছে ✅। Send form stacked-ই আছে, তবে Cancel + confirm modal হয়েছে; label বাঁয়ে (3/9) layout হুবহু নয় ⚠️।

## SMS পাঠানো
| # | Page | পুরনো (field/button/filter) | Go | অবস্থা |
|---|---|---|---|---|
| 1 | Quick SMS | Sender ID (required), schedule type + datetime, Enter Numbers, SMS Type radio (Text/Unicode), Message Content, char/SMS/char-per-sms/Estimated Cost, Insert SMS Template (modal table: SL/Name/Texts/Action), Cancel + Send → confirm modal (old/new balance, cost, sender, recipients, parts, rate, char info, preview) | Sender (optional, Non-Masking default), schedule, numbers, template select, content, encoding/char/segment/recipients/cost estimate, Send SMS | ✅ confirm modal (old/new balance, cost, sender, recipients, parts, rate, char, preview), Cancel, SMS-type radio (auto-detect + mismatch সতর্কতা), template modal table (SL/Name/Texts/Use) হয়েছে; sender-এ Non-Masking default option রয়ে গেছে (required label সহ) |
| 2 | Group SMS | উপরের সব + Select Group (নাম + contacts count), Range Start/End + live preview ("Sends to N contacts") | Group select, RangeFields, বাকি Quick-এর মতো | ✅ উপরের সব + range ধরে live preview ("Sends to N of M") ও cost estimate range অনুযায়ী |
| 3 | Bulk SMS | Sender, schedule, Upload file (.csv/.ods/.xlsx/.xls, required) + Download Example File, Range Start/End + preview, type radio, content + counter, template modal, Cancel/Send + confirm modal; `bulk-sms/count-numbers` endpoint | Sender, schedule, numbers textarea (বাড়তি), file (.csv/.txt, optional), range, content | ✅ .csv/.ods/.xlsx/.xls upload (server parse), Download Example File, file/range ধরে estimate (csv/txt live count, spreadsheet server count), confirm modal/Cancel/type radio; textarea বিকল্প রয়ে গেছে বলে file এখনো বাধ্যতামূলক নয় ⚠️(আংশিক) |

## Inbox / Sender / Template / Tariff
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 4 | SMS Inbox | ৩ KPI card (Total Received/Unread/Active Sender Numbers, রঙিন icon), Mark All Read, Refresh, search + status filter (All/Unread/Read), table: Status dot/From/Sent To/Message/Received At/Action (read/delete), unread badge | unread count, search, "শুধু অপঠিত" checkbox, Mark all read, table Sender/Receiver/Message/সময়/read/delete | ✅ ৩ KPI card (Total/Unread/Active Sender Numbers=distinct receiver), status select (All/Unread/Read), Refresh, Mark All Read, status dot + New badge |
| 5 | Sender IDs | Search, table SL/Sender Id/Created At/Type, pagination (read-only list) | নতুন request form (name+masking), table Sender/ধরন/Status/delete | ✅ search, SL, Created At, Type, status badge; request/delete বাড়তি রয়ে গেছে |
| 6 | Templates | Add new template (modal: name/status Active-Deactive/contents, Reset/Save), search, checkbox select-all + multi-delete, table checkbox/SL/Template Name/Contents/Created At/Status/Action (edit/delete) | inline create form (name/text/Active), search, "সব মুছুন", table নাম/লেখা/Status/toggle/delete | ✅ edit modal (নাম/লেখা/status), SL, Created At, checkbox select-all + selected multi-delete (delete-all আলাদা), status select Active/Deactive, Reset/Save |
| 7 | My Tariff & Rates (Plans) | Gradient header (balance + Recharge Balance btn), Non-Masking ও Masking বড় card: rate/part, feature list (160/70 char, routing, validity ইত্যাদি), Send Non-Masking/Masking SMS btn | ৩ plain card (balance+আনুমানিক SMS সংখ্যা, masking rate, non-masking rate) + আমার Plan card | ✅ gradient header (balance + Recharge Balance), Non-Masking/Masking বড় card (rate/part, feature list 160/70/routing/DLR/validity), Send Non-Masking/Masking SMS button |

## Recharge / Plans / Subscribers
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 8 | Recharges List | Make Recharge (modal: Recharge Amount, Reset/Save), search, table SL/Invoice No/Payment Gateway/Recharge Time/Amount/Status/Action, pagination | Billing page-এ মিলিত: balance, Plans card, Manual Recharge (amount **paisa**-তে + manual_data), table Invoice/Amount/Status/Show/Print; আলাদা BillingList-এ search/status/from/to filter, table Invoice/Customer/Amount/Status | ✅ Payment Gateway + Recharge Time + SL column, amount টাকায় input, payment method/TrxID/proof; আলাদা page নয়, Billing-এই Recharges List table (filter list-ও একই column) |
| 9 | Recharge Show | invoice detail | BillingInvoice: Invoice/Customer/Email/Phone/Plan/Status/Amount/Total SMS/Will Expire/Date/Notes + Print | ✅ (প্রায়) |
| 10 | Subscribers Plans List | search, table SL/Invoice No/Plan name/Payment Method/Price/Total SMS/Will Expire/Subscribe At/Status/Action; Subscribe modal: Plan Price (readonly), Payment Method (Bank/bKash/Rocket/Nagad/Upay), Transaction Id | Billing-এ plan card + এক-ক্লিকে "Plan নিন", subscriber list এক লাইনে (plan/price/status/Show/Print); BillingList generic | ✅ subscriber table-এ SL/invoice/plan/payment method/price/total SMS/will expire/subscribe at/status; subscribe modal-এ plan price (readonly) + payment method (Bank/bKash/Rocket/Nagad/Upay) + transaction id |
| 11 | Subscriber Show | subscription invoice detail | BillingInvoice (kind=subscriber) + Print | ✅ (প্রায়) |

## Campaigns
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 12 | Campaigns Messages (Manage) | recipient-list campaign: Add Campaigns btn, search, table SL/Campaign Name/Total Numbers/Created At/Status/Send Sms/Action (edit/delete) | send-record তালিকা: search/status/source filter, table ID/Sender/Message/প্রাপক/Segment/খরচ/Status/সময়/cancel/delete | ✅ recipient-list ধারণা: Add Campaigns form, table SL/Campaign Name/Total Numbers/Created At/Status/Send Sms/Edit/Delete (campaign_groups, user-scoped); নিচে send-record তালিকাও আছে। ⚠️ list CRUD route snippet যোগ করা বাকি |
| 13 | Create Campaign (Campaigns SMS) | Sender ID, Recipients (existing campaign select, নাম - total_numbers), Range Start/End + preview, schedule, type radio, content + counter, template, Cancel/Send + confirm modal | Campaign Name, Sender, Contact Group select, range, অথবা নম্বর textarea, schedule, content | ✅ existing campaign-list select (নাম - total_numbers), contact group, range preview, confirm modal/Cancel/type radio, campaign name এখন campaigns.name-এ persist হয় |
| 14 | Campaign Edit | recipient list edit page | আলাদা edit page নেই (CampaignShow আছে) | ✅ CampaignListEdit page (name/numbers/description/status + Send Sms); ⚠️ route snippet যোগ করা বাকি |

## Contacts Book
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 15 | Manage Groups | Add new group (modal: name/status), search, checkbox multi-delete, table checkbox/SL/Group Name/Created At/Status/Action | inline create (name), search, table Group name/Contacts count/inline rename/delete | ✅ Status (create + inline edit), SL, Created At, checkbox multi-delete |
| 16 | Group Edit | আলাদা edit page (name/status) | inline rename দিয়ে আংশিক | ✅ inline edit-এ name + status দুটোই (আলাদা page নয়) |
| 17 | Manage Contacts | Add New Contact btn, search, checkbox multi-delete, table checkbox/SL/Group Name/Number/Name/Email/Status/Action | search + group filter, table নাম/নম্বর/Groups/Edit/delete, Create/Bulk link | ✅ Email, Status, SL, Group Name column, checkbox multi-delete |
| 18 | Create Contacts | Select Group, Number (required), Status, Username, User E-mail, Reset/Save, Manage List btn | Group, Username (required), Number, E-mail | ✅ Status field, name optional (না দিলে নম্বরই নাম), Reset/Save, Manage List button |
| 19 | Edit Contact | group/number/status/name/email | group/name/number | ✅ group/number/status/name/email সব edit হয় |
| 20 | Bulk Contacts | Select Group, Upload file (.csv/.ods/.xlsx/.xls) + Download Example File, Status, Reset/Save | Group, file (.csv/.xlsx), template download link | ✅ .csv/.ods/.xlsx/.xls, Download Example File, Status select (import-এ email column-ও save হয়) |

## Queue / Reports
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 21 | Live SMS Monitoring | live data polling, KPI card (pulse LIVE), pending/failed তালিকা, action: cancel single, cancel all pending, retry single, retry all failed, cancel campaign | static count card + jobs pending/reserved/failed + recent table নম্বর/Message/Status/সময় | ✅ live polling (৫ সেকেন্ড, LIVE badge, pause), KPI card, cancel single/all pending, retry single/all failed, cancel campaign — বিদ্যমান backend endpoint-এ wired |
| 22 | Expense Summary | Export CSV, Print, date preset (Today/Yesterday/Last 7/This Month/Last Month/All Time), filter from/to/Sender ID/Operator (GP/BL/Robi/Teletalk), wallet balance, ৬ KPI card, operator/বিস্তারিত table | ReportNamed generic: summary card (raw key) + raw column table | ✅ date preset (Today/Yesterday/Last 7/This Month/Last Month/All Time), filter search/from/to/Sender ID/Operator (GP/BL/Robi/Teletalk), Export CSV, Print, wallet balance + KPI card, operator breakdown table |
| 23 | Advanced Analytics | Export CSV, Print, date preset, ৫ KPI (Total/Delivered SLA%/Failed/Pending/Total Spent), operator breakdown, message log | ReportNamed generic | ✅ preset/filter/export/print, KPI (Total/Delivered/SLA%/Failed/Pending/Total Spent), operator breakdown, message log |
| 24 | Quick Sms Report | search + Source filter (All/Web/API), table SL/Sender ID/Number/Source/Contents/SMS Count/Cost/Date & Time/Status, content modal (balance/cost/parts/sender/number/source/time/preview/Copy) | ReportNamed generic (handler-এর row যেমন আসে) | ✅ search + Source filter (Web/API/…), নির্দিষ্ট column শিরোনাম (SL/Sender ID/Number/Source/Contents/SMS Count/Cost/Date & Time/Status), content modal (sender/number/source/parts/cost/time/preview/Copy) |
| 25 | Group Sms Report | Quick report-এর ধাঁচ (search/source/column/modal) | ReportNamed generic | ✅ Quick report-এর ধাঁচেই |
| 26 | Campaigns Sms Report | একই ধাঁচ | ReportNamed generic | ✅ একই ধাঁচে |
| 27 | Subscriptions Report | subscriber report table + search | ReportNamed generic | ✅ preset/search/date filter, KPI, নির্দিষ্ট column, Export CSV + Print |
| 28 | Recharges Report | recharge report table + search | ReportNamed generic | ✅ একই |
| 29 | Transactions Report | transaction table + search | ReportNamed generic; আলাদা Reports page-এ delivery + balance ledger table আছে | ✅ preset/search/date filter, KPI (credits/debits), Export CSV + Print |

## Tickets / Developer / Profile / অন্যান্য
| # | Page | পুরনো | Go | অবস্থা |
|---|---|---|---|---|
| 30 | Support Tickets | Open New Ticket (modal), ৩ stats card (Open-Pending/Answered/Resolved-Closed), table Ticket #/Subject/Department/Priority badge/Status badge/Last Updated/Action | inline new-ticket form (department/subject/message/priority), table Ticket/বিষয়/Priority/Status | ✅ ৩ stats card (Open-Pending/Answered/Resolved-Closed), Department + Last Updated column, priority/status badge |
| 31 | Ticket Show | thread, reply, close | subject/department/priority/status/message, replies, reply form | ✅ Close Ticket button (বিদ্যমান endpoint), closed হলে reply form-এর বদলে notice |
| 32 | Api Key & Secret (client-secret) | Your Client Secret (দেখানো), Re-Generate, Documentation btn | DeveloperOptions: Client ID, API access, secret আছে/নেই, flash-এ একবার secret, regenerate btn; বাড়তি ApiKeys page (name/prefix/last used/revoke) | ⚠️ secret একবারই দেখানো হয় (নিরাপদ, হুবহু নয় — ইচ্ছাকৃত); Documentation + IP Whitelist button যোগ হয়েছে |
| 33 | API Documentation (developer-options) | docs page + module/SDK/extension download route | `/docs` link আছে; page-এর ভেতর এই pass-এ যাচাই হয়নি | ⚠️ অযাচাইকৃত |
| 34 | IP Whitelist (senderips) | info banner (detected current IP, Unrestricted/Enforced mode), Whitelist My Current IP, Add IP/CIDR modal, search, table SL/IP Address-Subnet/Note/Added Date/Status switch/Action | create form (ip/note), table IP/নোট/Status/toggle/delete | ✅ current IP banner + Unrestricted/Enforced mode, Whitelist My Current IP quick-add, Add IP/CIDR, search, SL, Added Date, status switch |
| 35 | Profile | cover + avatar card (Name/Username @/Email/Registration Date/Plan Name/Plan Expire), form: Name, Username (readonly), Email, Profile Picture, Current/New/Confirm password, Save Changes | role/balance/verified/plan expire/notifications link, form: name/email/phone/company/image/currency/current+new password | ✅ cover + avatar card (Name/@Username/Email/Registration Date/Plan Name/Plan Expire), username readonly, confirm password (UI required + server যাচাই) |
| 36 | Notifications | আলাদা blade নেই (header dropdown ধাঁচ) | আলাদা page: unread count, শুধু অপঠিত filter, mark all read, table Notification/সময়/খুলুন-পড়েছি | ✅ (বাড়তি page) |
| 37 | Messages History | Quick SMS + Group SMS btn, search, table SL/Campaign/Senderid ID/Number/Contents/Created At/Status | balance, search + status filter, table নম্বর/Sender/Message/Segment/খরচ/Status-DLR/সময়, Quick SMS btn | ✅ SL + Campaign column (নাম/#id, link সহ), Quick + Group SMS button |
| 38 | Payments (recharge gateways) | gateway tab তালিকা, প্রতি gateway: Gateway Name/Recharge Amount/Gateway Currency/Gateway Charge/Payable Amount, phone (প্রয়োজনে), Instructions, manual হলে proof image + TrxID/reference field, Pay Now | Gateways page gateway CRUD (name/driver/mode/charge/config_ref/status) — customer checkout নয়; Billing-এ manual recharge | ✅ PaymentsCheckout page: gateway tab, gateway name/currency/charge/payable, amount (টাকা) / plan select, instructions, manual হলে phone + proof image + TrxID, Pay Now — mock/manual-pending, আসল payment নয়। ⚠️ GET route snippet যোগ করা বাকি |
| 39 | Paystack/Razorpay view | gateway checkout view | আলাদা page নেই | ❌ আসল Paystack/Razorpay checkout হয়নি — live credential + Sophia-র অনুমোদন লাগবে; mock checkout page-এ gateway tab হিসেবে এলে একই UI চলবে |

## সারসংক্ষেপ (দ্বিতীয় pass-এর পর)
- ✅ মিলেছে: প্রায় সব page (১–৩৮) — উপরের table দেখুন; Layout/sidebar কাঠামো আগের মতোই।
- ⚠️ আংশিক/ইচ্ছাকৃত ভিন্ন: Bulk file বাধ্যতামূলক নয় (textarea বিকল্প), client secret একবার দেখানো, sidebar Inbox/LIVE badge নেই (Layout ছোঁয়া হয়নি), send form label layout stacked।
- ❌ নেই: Paystack/Razorpay আসল checkout (credential + অনুমোদন লাগবে)।
- নতুন migration `2026_12_18_190100_customer_panel_parity_columns`: contacts.email/status, contact_groups.status, campaigns.name, plan_subscribes.payment_method/transaction_id, recharges.payment_method/transaction_id/proof_image।
- যাচাই: `go vet ./...` ✅, নতুন ১২টি feature test ✅, `npm run types:check` ✅, `npm run build` ✅। পুরো suite-এ শুধু reseller pass-এর ২টি test fail (route snippet বাকি, এই pass-এর নয়)।

## বাকি কাজ
1. **Route snippet যোগ করা (integrator)**: campaign-lists CRUD (POST/GET edit/PUT/DELETE) + `GET /payments/checkout` — snippet report-এ দেওয়া। এগুলো ছাড়া recipient-list Add/Edit/Delete আর checkout page 404 দেবে (Send Sms → Create Campaign-এ list select বিদ্যমান route-এই চলে, list row থাকলে)।
2. Paystack/Razorpay/bKash live checkout: credential + অনুমোদন পেলে mock-এর জায়গায় আসল gateway wiring।
3. Sidebar Inbox unread badge + LIVE badge (Layout.tsx)।
4. জানা সীমাবদ্ধতা: legacy .xls থেকে শুধু printable text/নম্বর উদ্ধার হয় (full BIFF parse নয়); Reports-এর operator breakdown ও sender filter loaded row (সর্বোচ্চ ২০/৫০০০ export) ধরে; contact/group Deactive status এখনো group send আটকায় না (শুধু manage/display parity); Inbox Active Sender Numbers = distinct receiver (সর্বোচ্চ ৫০০০ row scan)।
