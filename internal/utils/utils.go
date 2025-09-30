package utils

import (
	"encoding/csv"
	"fmt"
	"os"
	"secret/internal/models"
	"strconv"
	"strings"
)

func InitDataset(filename string) (rec map[string]*models.Record, etc map[string][]string, err error) {
	rec = map[string]*models.Record{}
	etc = map[string][]string{}

	data, err := parseCSV(filename)
	if err != nil {
		return nil, nil, err
	}

	sr := getServiceThemes()
	etc[models.Services] = sr
	etc[models.CountServices] = []string{strconv.Itoa(len(sr))}
	etc[models.CountRecords] = []string{strconv.Itoa(len(data))}

	for i, v := range data {
		rec[strconv.Itoa(i)] = v
	}

	return
}

func parseCSV(filename string) ([]*models.Record, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия файла: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','
	reader.LazyQuotes = true

	// читаем заголовки
	_, err = reader.Read()
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения заголовков: %w", err)
	}

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения строк: %w", err)
	}

	records := make([]*models.Record, 0, len(rows))
	for _, row := range rows {
		if len(row) < 17 {
			continue
		}
		row[10] = strings.ReplaceAll(row[10], "[", "")
		row[10] = strings.ReplaceAll(row[10], "]", "")
		row[10] = strings.ReplaceAll(row[10], "'", "")
		r := &models.Record{
			URL:    row[0],
			Title:  row[1],
			Status: row[2],
			//PreviewText:                   row[3],
			//FullText: row[4],
			Time:   row[5],
			Rating: row[6],
			//Clean:                         row[7],
			//WordCount:                     row[8],
			//CleanedTextLemmatized:         row[9],
			ExtractedPhrases: strings.Split(row[10], ", "),
			//CleanedTextNoStop:             row[11],
			//CleanedTextFixed:              row[12],
			//CleanedTextNoStopWithoutWorst: row[13],
			Services:          strings.Split(row[14], ", "),
			NumbersOfServices: strings.Split(row[15], ", "),
			WorkedPhrases:     strings.Split(row[16], ", "),
		}
		records = append(records, r)
	}

	return records, nil
}

func getServiceThemes() []string {
	return []string{
		"Вклады",
		"Кредиты",
		"Финансовый план",
		"Инвестиции",
		"Ипотека",
		"Газпромбанк Мобайл",
		"Страховые и сервисные продукты",
		"Счета и переводы",
		"Кредитный рейтинг",
		"Отчет о кредитной истории",
		"Обмен валют",
		"Обслуживание в офисе",
		"Переводы за рубеж",
		"Gazprom Pay",
		"Система дистанционного банковского обслуживания",
		"Мобильное приложение",
		"Дистанционное обслуживание",
	}
}
