# danubedata_notification_preference

Configures one notification category and channel for the authenticated user in the selected project. Set `project_id` to the provider's explicit `team_id`. Set `user_id` to the token owner's numeric user ID. This resource requires an API version that returns both identities from the notification preferences endpoint.

Choose a category, channel and digest frequency from the available options returned by `GET /notification-preferences`. Set the required `enabled` flag to control delivery. Terraform manages only the selected preference and preserves the user's other preferences.

Import using `project_id/user_id/category/channel`. Removing the resource leaves the preference in place because the API's reset operation affects every preference for the user and project.
