package provider

// The template update API accepts these writable fields at the object level.
var accessReviewTemplateUpdateFields = []updateMaskField{
	{"access_review_duration", "accessReviewDuration"},
	{"accuracy_issue_action", "accuracyIssueAction"},
	{"annotations", "annotations"},
	{"auto_close_campaign", "autoCloseCampaign"},
	{"auto_close_decision", "autoCloseDecision"},
	{"auto_generate_report", "autoGenerateReport"},
	{"auto_start_campaign", "autoStartCampaign"},
	{"column_config", "columnConfig"},
	{"default_view", "defaultView"},
	{"description", "description"},
	{"display_name", "displayName"},
	{"exempt_certified_access_conflicts", "exemptCertifiedAccessConflicts"},
	{"inclusion_scope", "inclusionScope"},
	{"is_campaign_schedule_enabled", "isCampaignScheduleEnabled"},
	{"next_scheduled_campaign_at", "nextScheduledCampaignAt"},
	{"notification_config", "notificationConfig"},
	{"policy_id", "policyId"},
	{"recurrence_rule", "recurrenceRule"},
	{"review_instructions", "reviewInstructions"},
	{"scope", "scope"},
	{"scope_type", "scopeType"},
	{"signature_config", "signatureConfig"},
	{"slack_channel", "slackChannel"},
	{"use_policy_override", "usePolicyOverride"},
}
