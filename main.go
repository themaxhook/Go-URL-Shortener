package main

import (
	"encoding/json"
	"net/http"
	"sync"
)
var mu sync.Mutex;
type URLData struct{
	 LongURL string `json:"long_url"`;
}
 var counter = 1;
var hash1 = make(map[string]string)//first map actualURL - shortenURL for post req
var hash2 = make(map[string]string)//second map shortenURL - actualURL for get req
const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
func encodedURL(data int)string{
if data == 0 {return "0";}

res:="";
 for data > 0 {
	rem := data % 62;//remainder
	res = string(chars[rem]) + res;
	data = data/62;//quotient
 }
return res;
} 
// func home(w http.ResponseWriter, r * http.Request){
// 	if(r.Method != "GET"){
// 		http.Error(w, "Wrong Method", http.StatusMethodNotAllowed);
// 		return;
// 	}
// 	http.ServeFile(w, r, "index.html");
// }
func shortenUrl(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*")             // Allow any website to access
    w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS") // Allow POST and Preflight
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")  // Allow JSON headers

    // 2. Handle the "Preflight" request
    // Browsers send OPTIONS before the actual POST to check permissions
    if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
        return
    }
	//////////////////////////////////////////////////////
	defer r.Body.Close();// this will work at the end of function
	//  but here we are saying to server listen record this command and exec it until the fnc ends and this will release memory and prevent memory leaks.
	// If mulitple users hit this route then their may possible bcz of less memory it will crash bcz os gives memory to open r.both and consider it as tap that we are openening tap
	var data URLData;

	if(r.Method!="POST"){
		http.Error(w, "Bad Request", http.StatusMethodNotAllowed);
		return;
	}
	err:=json.NewDecoder(r.Body).Decode(&data);
	if(err!=nil){
		http.Error(w, "Invalid JSON", http.StatusBadRequest);
		return;
	}

	//its time to encode url using base62
	//1st we check it exists or not through hash1
	actualURL := data.LongURL;
	mu.Lock(); 
	shortCode, ok := hash1[actualURL];
	mu.Unlock();
   if(ok){//already exits
		w.Write([]byte("http://localhost:8080/r/" + shortCode));
		return;
   } else{
	//generate and add
	mu.Lock();//critical section start
	newCode:=encodedURL(counter);
	counter++;
	hash1[actualURL] = newCode;
	hash2[newCode] = actualURL;
	mu.Unlock();//critical section end
	w.Write([]byte("http://localhost:8080/r/" + newCode));
	return;
   }
}

func accessing(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*");
	////////////////////////////////////////////////////////
if(r.Method!="GET"){
	http.Error(w, "Wrong Method", http.StatusMethodNotAllowed);
	return;
}
	shortCode := r.URL.Path[3:];
	mu.Lock();
	check, ok := hash2[shortCode];
	mu.Unlock();
	if(ok){
		http.Redirect(w, r, check, http.StatusFound);
		return;
	} else{
		http.Error(w, "Bad Request", http.StatusBadRequest);
		return;
	}
}


func main(){
http.HandleFunc("/add", shortenUrl);//post req and adding a url for making it shortener and sends in res
http.HandleFunc("/r/", accessing);//sending a get req through shorten url	
http.ListenAndServe(":8080", nil);
}


//note: if i use /r then map but map is storing 