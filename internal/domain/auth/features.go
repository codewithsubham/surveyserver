package auth

type Feature string

const (
	FeatureDashboard Feature = "dashboard"
	FeatureAnalytics Feature = "analytics"

	// User management features
	FeatureUserList   Feature = "user_list"
	FeatureUserCreate Feature = "user_create"
	FeatureUserEdit   Feature = "user_edit"
	FeatureUserDelete Feature = "user_delete"

	// Survey features
	FeatureSurveyList    Feature = "survey_list"
	FeatureSurveyCreate  Feature = "survey_create"
	FeatureSurveyEdit    Feature = "survey_edit"
	FeatureSurveyDelete  Feature = "survey_delete"
	FeatureSurveyPublish Feature = "survey_publish"

	// Panel features
	FeaturePanelList   Feature = "panel_list"
	FeaturePanelCreate Feature = "panel_create"
	FeaturePanelManage Feature = "panel_manage"

	// Settings features
	FeatureSettings      Feature = "settings"
	FeatureSettingsAdmin Feature = "settings_admin"

	// Reports features
	FeatureReports       Feature = "reports"
	FeatureReportsExport Feature = "reports_export"
)

// GetFeaturesByRole returns the list of features allowed for a role
func GetFeaturesByRole(role Role) []Feature {
	switch role {
	case SUPERADMIN:
		return []Feature{
			// All features
			FeatureDashboard,
			FeatureAnalytics,
			FeatureUserList,
			FeatureUserCreate,
			FeatureUserEdit,
			FeatureUserDelete,
			FeatureSurveyList,
			FeatureSurveyCreate,
			FeatureSurveyEdit,
			FeatureSurveyDelete,
			FeatureSurveyPublish,
			FeaturePanelList,
			FeaturePanelCreate,
			FeaturePanelManage,
			FeatureSettings,
			FeatureSettingsAdmin,
			FeatureReports,
			FeatureReportsExport,
		}
	case ADMIN:
		return []Feature{
			FeatureDashboard,
			FeatureAnalytics,
			FeatureUserList,
			FeatureUserCreate,
			FeatureUserEdit,
			FeatureSurveyList,
			FeatureSurveyCreate,
			FeatureSurveyEdit,
			FeatureSurveyPublish,
			FeaturePanelList,
			FeaturePanelCreate,
			FeatureSettings,
			FeatureReports,
			FeatureReportsExport,
		}
	case PANALIST:
		return []Feature{
			FeatureDashboard,
			FeatureSurveyList,
			FeaturePanelList,
			FeatureSettings,
		}
	case CLIENT:
		return []Feature{
			FeatureDashboard,
			FeatureSurveyList,
		}
	default:
		return []Feature{}
	}
}

// HasFeature checks if a role has access to a specific feature
func HasFeature(role Role, feature Feature) bool {
	features := GetFeaturesByRole(role)
	for _, f := range features {
		if f == feature {
			return true
		}
	}
	return false
}
