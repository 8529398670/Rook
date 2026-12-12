package models

// TemplateUserDataOnly sets the app's own parts aside, leaving only the
// template's, and answers how to put them back. The template's copy and
// mirror tests (routes/user_data_test.go, mirrors_test.go) register parts of
// their own and check the exact list, which Rook's parts (rook_user_data.go)
// would otherwise join. For tests only.
func TemplateUserDataOnly() ( restore func() ) {
	saved := userDataParts
	userDataParts = templateUserData()
	restore = func() { userDataParts = saved }
	return
}
