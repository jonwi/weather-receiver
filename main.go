package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"cloud.google.com/go/firestore"
	"github.com/gorilla/schema"
)

/* example data
PASSKEY: 45A7D7AEBD6B229E72133CC082510AEA
vpd: 0.175
baromabsin: 29.503
humidity: 53
solarradiation: 437.22
dateutc: 2026-03-30 14:45:04
hourlyrainin: 0.000
runtime: 1043778
heap: 22256
rainratein: 0.000
interval: 20
windspeedmph: 4.47
windgustmph: 6.93
maxdailygust: 12.53
uv: 4
weeklyrainin: 0.047
baromrelin: 30.277
tempf: 50.7
monthlyrainin: 0.520
totalrainin: 54.177
model: WS2900_V2.02.01
stationtype: EasyWeatherPro_V5.2.6
humidityin: 51
winddir: 341
eventrainin: 0.047
dailyrainin: 0.047
yearlyrainin: 5.520
tempinf: 67.8
wh65batt: 0
freq: 868M
*/

type WeatherData struct {
	PASSKEY        string  `firestore:"PASSKEY" form:"PASSKEY"`
	Vpd            float64 `firestore:"vpd" form:"vpd"`
	Baromabsin     float64 `firestore:"baromabsin" form:"baromabsin"`
	Humidity       float64 `firestore:"humidity" form:"humidity"`
	Solarradiation float64 `firestore:"solarradiation" form:"solarradiation"`
	Dateutc        string  `firestore:"dateutc" form:"dateutc"`
	Hourlyrainin   float64 `firestore:"hourlyrainin" form:"hourlyrainin"`
	Runtime        float64 `firestore:"runtime" form:"runtime"`
	Heap           float64 `firestore:"heap" form:"heap"`
	Rainratein     float64 `firestore:"rainratein" form:"rainratein"`
	Interval       float64 `firestore:"interval" form:"interval"`
	Windspeedmph   float64 `firestore:"windspeedmph" form:"windspeedmph"`
	Windgustmph    float64 `firestore:"windgustmph" form:"windgustmph"`
	Maxdailygust   float64 `firestore:"maxdailygust" form:"maxdailygust"`
	Uv             float64 `firestore:"uv" form:"uv"`
	Weeklyrainin   float64 `firestore:"weeklyrainin" form:"weeklyrainin"`
	Baromrelin     float64 `firestore:"baromrelin" form:"baromrelin"`
	Tempf          float64 `firestore:"tempf" form:"tempf"`
	Monthlyrainin  float64 `firestore:"monthlyrainin" form:"monthlyrainin"`
	Totalrainin    float64 `firestore:"totalrainin" form:"totalrainin"`
	Model          string  `firestore:"model" form:"model"`
	Stationtype    string  `firestore:"stationtype" form:"stationtype"`
	Humidityin     float64 `firestore:"humidityin" form:"humidityin"`
	Winddir        float64 `firestore:"winddir" form:"winddir"`
	Eventrainin    float64 `firestore:"eventrainin" form:"eventrainin"`
	Dailyrainin    float64 `firestore:"dailyrainin" form:"dailyrainin"`
	Yearlyrainin   float64 `firestore:"yearlyrainin" form:"yearlyrainin"`
	Tempinf        float64 `firestore:"tempinf" form:"tempinf"`
	Wh65batt       float64 `firestore:"wh65batt" form:"wh65batt"`
	Freq           string  `firestore:"freq" form:"freq"`
}

var decoder = schema.NewDecoder()

func weatherHandler(ctx context.Context, client *firestore.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The Ecowitt protocol uses URL-encoded POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse the incoming form data
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form data", http.StatusBadRequest)
			return
		}

		var weatherData WeatherData

		err = decoder.Decode(&weatherData, r.PostForm)

		if err != nil {
			http.Error(w, "Error parsing form data", http.StatusBadRequest)
			return
		}

		fmt.Println("\n--- New Weather Data Received ---")

		fmt.Printf("Weatherdata %+v \n", weatherData)

		fmt.Println("---------------------------------")

		_, err = client.Collection("weatherdata").Doc(weatherData.Dateutc).Set(ctx, weatherData)
		if err != nil {
			http.Error(w, "Error saving data to firestore", http.StatusBadRequest)
			return
		}

		// The station expects a 200 OK response, otherwise it may retry or report an error
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Data received successfully"))
	}
}

func main() {
	ctx := context.Background()

	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		log.Fatal("GOOGLE_CLOUD_PROJECT enviroment variable is not set")
	}

	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/weather", weatherHandler(ctx, client))

	log.Printf("Listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
