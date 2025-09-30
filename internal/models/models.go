package models

//go:generate easyjson -all models.go

const (
	Services      = "services"
	CountServices = "countServices"
	CountRecords  = "records"
)

//easyjson:json
type Record struct {
	URL         string
	Title       string
	Status      string
	PreviewText string
	//FullText                      string
	Time   string
	Rating string
	//Clean                         string
	//WordCount                     string
	//CleanedTextLemmatized         string
	ExtractedPhrases []string
	//CleanedTextNoStop             string
	//CleanedTextFixed              string
	//CleanedTextNoStopWithoutWorst string
	Services          []string
	NumbersOfServices []string
	WorkedPhrases     []string
}

//easyjson:json
type DashBoardData struct {
	DataRaw map[string]*Record
	EtcData map[string][]string
}
