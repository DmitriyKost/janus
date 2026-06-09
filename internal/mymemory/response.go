package mymemory

type translation struct {
	TranslatedText string `json:"translatedText"`
}

type response struct {
	Translation translation `json:"responseData"`
}
