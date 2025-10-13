package googleTranslator

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
)

type translationBody struct {
	From string `json:"from"`
	To   string `json:"to"`
	Q    string `json:"q"`
}

func TranslatorHandler(sourceLang, targetLang, sourceText string) string {
	/*
		Назначение:
			Возврат переведённого с помощью сервиса текста

		Аргументы:
			sourceLang: язык изначального текста, тип string
			targetLang: язык перевода, тип string
			sourceText: изначальный текст, тип string

		Возвращаемое значение:
			Cтрока типа string
	*/
	var apiKey string
	if apiKey = os.Getenv("RAPIDAPI_KEY"); apiKey == "" {
		return "API ключ отсутствует в .env"
	} else {
		apiKey = os.Getenv("RAPIDAPI_KEY")
	}

	var requestData translationBody = translationBody{
		From: LanguagesMap[sourceLang],
		To:   LanguagesMap[targetLang],
		Q:    sourceText,
	}

	var err error
	var jsonData []byte
	jsonData, err = json.Marshal(requestData)
	if err != nil {
		panic(err)
	}

	var url string = "https://rapid-translate-multi-traduction.p.rapidapi.com/t"

	var payload *strings.Reader = strings.NewReader(string(jsonData))

	var req *http.Request
	req, _ = http.NewRequest("POST", url, payload)

	req.Header.Add("x-rapidapi-key", apiKey)
	req.Header.Add("x-rapidapi-host", "rapid-translate-multi-traduction.p.rapidapi.com")
	req.Header.Add("Content-Type", "application/json")

	var res *http.Response
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	var body []byte
	body, _ = io.ReadAll(res.Body)

	var translatedText []string
	err = json.Unmarshal(body, &translatedText)
	if err != nil {
		panic(err)
	}
	return translatedText[0]
}
