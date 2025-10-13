package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	aibit "github.com/Solbreen/ers-lw1/pkg/aibit"
	gt "github.com/Solbreen/ers-lw1/pkg/googleTranslator"
	"github.com/Solbreen/ers-lw1/pkg/utils"
)

func main() {
	utils.LoadEnv()

	var app fyne.App = app.New()
	var window fyne.Window = app.NewWindow("Translator")
	window.Resize(fyne.NewSize(800, 600))

	var sourceLang *widget.Select = widget.NewSelect(gt.LanguagesNames, nil)
	var targetLang *widget.Select = widget.NewSelect(gt.LanguagesNames, nil)

	var sourceText *widget.Entry = widget.NewMultiLineEntry()
	sourceText.SetPlaceHolder("Введите текст для перевода...")
	sourceText.Wrapping = fyne.TextWrapWord

	var targetText *widget.Entry = widget.NewMultiLineEntry()
	targetText.SetPlaceHolder("Перевод появится здесь...")
	targetText.Wrapping = fyne.TextWrapWord

	var lastValue string = ""
	targetText.OnChanged = func(s string) {
		if s != lastValue {
			targetText.SetText(lastValue)
		}
	}
	setTarget := func(s string) {
		lastValue = s
		targetText.SetText(s)
	}

	var translateBtn *widget.Button = widget.NewButton("Перевести", nil)
	var clearBtn *widget.Button = widget.NewButton("Очистить", nil)

	var translatorSelect *widget.Select = widget.NewSelect([]string{"Google Translator", "Yandex Translator"}, func(selected string) {
		updateTranslationInterface(selected, sourceLang, targetLang, sourceText, targetText)
	})
	translatorSelect.SetSelected("Google Translator")

	translateBtn.OnTapped = func() {
		performTranslation(translatorSelect.Selected, sourceLang.Selected, targetLang.Selected, sourceText.Text, targetText, setTarget)
	}

	clearBtn.OnTapped = func() {
		sourceText.SetText("")
		lastValue = ""
		targetText.SetText("")
	}

	var translatorPanel *fyne.Container = container.NewHBox(
		widget.NewLabel("Выберите переводчик:"),
		translatorSelect,
		layout.NewSpacer(),
	)

	var languagePanel *fyne.Container = container.NewHBox(
		widget.NewLabel("Исходный язык:"),
		sourceLang,
		widget.NewLabel("Целевой язык:"),
		targetLang,
	)

	var controlPanel *fyne.Container = container.NewHBox(
		clearBtn,
		layout.NewSpacer(),
		translateBtn,
	)

	var sourcePanel *fyne.Container = container.NewBorder(
		nil, controlPanel, nil, nil,
		container.NewPadded(sourceText),
	)

	var targetPanel *fyne.Container = container.NewBorder(
		nil, nil, nil, nil,
		container.NewPadded(targetText),
	)

	var textSplit *container.Split = container.NewHSplit(sourcePanel, targetPanel)
	textSplit.Offset = 0.5

	var mainContainer *fyne.Container = container.NewBorder(
		translatorPanel,
		nil,
		nil,
		nil,
		container.NewBorder(
			languagePanel,
			nil,
			nil,
			nil,
			textSplit,
		),
	)

	updateTranslationInterface("Google Translator", sourceLang, targetLang, sourceText, targetText)

	window.SetContent(mainContainer)
	window.ShowAndRun()
}

func updateTranslationInterface(translator string, sourceLang, targetLang *widget.Select, sourceText, targetText *widget.Entry) {
	/*
		Назначение:
			Инициализация интерфейса для выбранного переводчика

		Аргументы:
			translator: переводчик, тип string
			sourceLang: язык изначального текста, тип *widget.Select
			targetLang: язык перевода, тип *widget.Select
			sourceText: виджет, в который вводится изначальный текст, тип *widget.Entry
			targetText: виджет, в котором должен отображаться переведённый текст, тип *widget.Entry

		Возвращаемое значение:
			Нет
	*/
	switch translator {
	case "Google Translator":
		sourceLang.Options = gt.LanguagesNames
		sourceLang.SetSelected("Русский")
		targetLang.Options = gt.LanguagesNames
		targetLang.SetSelected("Английский")
		sourceText.SetPlaceHolder("Введите текст...")

	case "Yandex Translator":
		sourceLang.Options = aibit.LanguagesNames
		sourceLang.SetSelected("Русский")
		targetLang.Options = aibit.LanguagesNames
		targetLang.SetSelected("Английский")
		sourceText.SetPlaceHolder("Введите текст...")
	}
}

func performTranslation(translator, sourceLang, targetLang, text string, targetText *widget.Entry, setTarget func(string)) {
	/*
		Назначение:
			Вызывает функцию для перевода текста выбранного переводчика и выводит переведённый текст.

		Аргументы:
			translator: переводчик, тип string
			sourceLang: язык изначального текста, тип string
			targetLang: язык перевода, тип string
			text: изначальный текст, тип string
			targetText: виджет, в котором должен отображаться переведённый текст, тип *widget.Entry

		Возвращаемое значение:
			Нет
	*/
	if text == "" {
		setTarget("Введите текст для перевода...")
		return
	}

	switch translator {
	case "Google Translator":
		setTarget(gt.TranslatorHandler(sourceLang, targetLang, text))
	case "Yandex Translator":
		setTarget(aibit.TranslatorHandler(sourceLang, targetLang, text))
	}
}
