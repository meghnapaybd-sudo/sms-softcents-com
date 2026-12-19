package campaigns

// Create Campaign page (PHP users/campaigns/create), separate from the
// Manage Campaigns list. Submitting creates the campaign and sends it
// through the same mock-gateway path as every other send (source
// "campaign", balance debited up front); scheduling queues it instead.
//
// The campaign name persists to campaigns.name, and recipients may
// come from a saved recipient list (campaign_groups, PHP Recipients
// select), a contact group, typed numbers, or a mix.

import (
	"strconv"
	"strings"

	"go.laravel.com/model"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sendsms"
	"app/models"
)

type CreateForm struct {
	Name     string `json:"name"`
	SenderID *int64 `json:"sender_id"`
	SmsType  string `json:"sms_type"`
	GroupID  int64  `json:"group_id"`
	// CampaignListID is a saved recipient list (campaign_groups id).
	CampaignListID int64  `json:"campaign_list_id"`
	Recipients     string `json:"recipients"`
	RangeStart     int64  `json:"range_start"`
	RangeEnd       int64  `json:"range_end"`
	Body           string `json:"body"`
	ScheduleType   string `json:"schedule_type"`
	ScheduledAt    string `json:"scheduled_at"`
}

func (f *CreateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.Recipients, rule.Max(200000)),
	)
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	props, err := sendsms.SendProps(r, user)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := sendsms.OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	props["groups"] = groups
	lists, err := OwnLists(r, user)
	if err != nil {
		return web.Fail(err)
	}
	props["recipient_lists"] = lists
	// "Send Sms" action on a recipient list lands here pre-selected.
	if id, err := strconv.ParseInt(r.URL.Query().Get("list"), 10, 64); err == nil && id > 0 {
		props["selected_list_id"] = id
	}
	return inertia.Render("CampaignCreate", props)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CreateForm]()
	if err != nil {
		return web.Fail(err)
	}
	scheduledAt, err := sendsms.ParseSchedule(form.ScheduleType, form.ScheduledAt)
	if err != nil {
		return web.Invalid("scheduled_at", err.Error())
	}

	var numbers []string
	if form.CampaignListID > 0 {
		list, err := model.Query[models.CampaignGroup]().
			WhereEq("id", form.CampaignListID).WhereEq("user_id", user.ID).
			First(r)
		if err != nil {
			return web.Invalid("campaign_list_id", "Selected campaign list not found.")
		}
		numbers = append(numbers, sendsms.ApplyRange(
			sendsms.ExtractNumbers(list.Numbers), form.RangeStart, form.RangeEnd)...)
	}
	if form.GroupID > 0 {
		groupNumbers, _, gerr := sendsms.GroupNumbers(r, user, form.GroupID, form.RangeStart, form.RangeEnd)
		if gerr != nil {
			return web.Invalid("group_id", gerr.Error())
		}
		numbers = groupNumbers
	}
	if typed := strings.TrimSpace(form.Recipients); typed != "" {
		// Typed numbers are validated strictly by Dispatch; pass the raw
		// text through so invalid numbers are reported, not dropped.
		numbers = append(numbers, typed)
	}
	if len(numbers) == 0 {
		return web.Invalid("recipients", "Select a campaign list / contact group or enter numbers.")
	}

	name := strings.TrimSpace(form.Name)
	result, err := sendsms.DispatchNamed(r, user, form.SenderID, numbers, form.Body, "campaign", scheduledAt, &name)
	if err != nil {
		return sendsms.DispatchError(err)
	}
	sendsms.SentToast(r, result, scheduledAt)
	return web.RedirectRoute("campaigns.index")
}
