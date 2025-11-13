package main

import (
    "fmt"
    "net/http"
    "time"
    "io/ioutil"
    "bytes"
    "io"
    "os"
)

var timevar time.Time
var op_finished = make(chan bool, 1)
var prog_finished = make(chan bool, 2)
var write_finished = make(chan bool, 1)

func datefunc(w http.ResponseWriter, req *http.Request) {
    <- op_finished
    if req.Method == http.MethodPost {
        contentType := req.Header.Get("Content-type")
        if contentType != "text/plain" {
            w.WriteHeader(http.StatusInternalServerError)
            fmt.Fprintf(w, "Not supported content type")
            op_finished <- true
            return
	}
        defer req.Body.Close()
        b, err := ioutil.ReadAll(req.Body)
        if err != nil {
            panic(err)
            op_finished <- true
            return
        }
        layout := "2006-01-02T15:04:05.000Z"
        t, err := time.Parse(layout, string(b[:]))
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            fmt.Fprintf(w, "Couldn't parse date")
            op_finished <- true
            return
        }
        timevar = t
    } else if req.Method == http.MethodGet {
        fmt.Fprintf(w, timevar.String())
    }
    op_finished <- true
}


func main() {
    //server
    go func() {
        op_finished <- true
        http.HandleFunc("/", datefunc)
        http.ListenAndServe(":8090", nil)
    }()

    //writer client
    go func() {
        var url = "http://localhost:8090"
        for {
            _, err := http.Get(url)
            if err == nil {
                break
            }
        }
        var dateStr = []byte("2014-11-12T11:45:27.371Z")
        var reqBody = bytes.NewReader(dateStr)
        postResp, err := http.Post(url, "text/plain", reqBody)
        if err != nil {
            panic(err)
        }
        if postResp.StatusCode != 200 {
            fmt.Printf("Could not set date")
            os.Exit(0)
        }
        write_finished <- true
        prog_finished <- true
    }()

    //reader client
    go func() {
        var url = "http://localhost:8090"
        for {
            _, err := http.Get(url)
            if err == nil {
                break
            }
        }

        <- write_finished

        getResp, err := http.Get(url)
        if err != nil {
           panic(err)
        }
        defer getResp.Body.Close()
        resBody, err := io.ReadAll(getResp.Body)
        if err != nil {
            fmt.Printf("couldn't read response body: %s\n", err)
            os.Exit(0)
        }
        fmt.Println(string(resBody[:]))
        prog_finished <- true
    }()
    <- prog_finished
    <- prog_finished
}
