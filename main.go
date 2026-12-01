package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type serverHealthPayload struct {
	ServerId string `json:"server_id"`;
	CpuUsage string `json:"cpu_usage"`;

}

func check (e error) {
	if e != nil {
		panic(e);
	}
}

func load_dot_env() {
	err := godotenv.Load(".env");

	check(err);
}

func get_current_load_avg(total_load_avg string) string {
	load_averages := strings.Split(total_load_avg, " ");

	// Only interested in the 15 min load avg
	return load_averages[1];
}

func send_cpu_data(load_avg string, url string) {
	// Encode the json data first
	payload := &serverHealthPayload{
		ServerId: "1", // This will have to be filled somehow
		CpuUsage: load_avg,
	}
	json_payload, _ := json.Marshal(payload);
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(json_payload));
	check(err);

	fmt.Println(string(json_payload));
	response_data, err := io.ReadAll(resp.Body);
	fmt.Println("Got response: ", string(response_data));

	resp.Body.Close();
}

func main() {
	load_dot_env();
	url := os.Getenv("API_ENDPOINT");
	path := "/proc/loadavg";
	load_averages, err := os.ReadFile(path);

	check(err);

	load_avg := get_current_load_avg(string(load_averages));
	fmt.Println("The load avg is ", load_avg);
	send_cpu_data(load_avg, url);
}