package main

import ("encoding/json"; "fmt")

type course struct {
	Name string `json:"course_name"`
	Price int
	Platform string `json:"website"`
	Password string `json:"-"`
	Tags []string `json:"tags,omitempty"`
}

func main () {
	EncodeJson()
	DecodeJson()
}

func EncodeJson () {
	djalilCourses := []course {
		{"Python", 199, "https://python.org", "password123", []string{"python", "programming", "data science"}},
		{"Rust", 499, "https://java.com", "password456", []string{"backend", "rust", "Solana"}},
		{"Go Lang", 299, "https://cpp.com", "password789", []string{}},
		{"JavaScript", 99, "https://javascript.org", "password012", []string{"js", "frontend", "web development"}},
	}

	finalJson, err := json.MarshalIndent(djalilCourses, "", "\t")

	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}

func DecodeJson () {
	jsonData := []byte(`
		{
			"course_name": "Python", 
			"price": 199, 
			"website": "https://python.org", 
			"password": "password123", 
			"tags": ["python", "programming", "data science"]
		}
	`)

	var djalilCourse course

	checkValid := json.Valid(jsonData)

	if !checkValid {
		fmt.Println("Invalid JSON")
		return
	} else {
		fmt.Println("Valid JSON")
		json.Unmarshal(jsonData, &djalilCourse)
		fmt.Printf("%#v\n", djalilCourse)
	}

	var myData map[string]interface{}

	json.Unmarshal(jsonData, &myData)
	fmt.Printf("%#v\n", myData)

	for k, v := range myData {
		fmt.Printf("%s: %v and type %T \n", k, v, v)
	}
}