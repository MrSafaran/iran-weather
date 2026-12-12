package main

import (
	"sort"
	"strings"
)

// City is a curated Iranian city with coordinates used by the weather API.
type City struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	NameFa    string  `json:"nameFa"`
	Province  string  `json:"province"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

var cities = []City{
	{ID: "tehran", Name: "Tehran", NameFa: "تهران", Province: "Tehran", Latitude: 35.6892, Longitude: 51.3890},
	{ID: "mashhad", Name: "Mashhad", NameFa: "مشهد", Province: "Razavi Khorasan", Latitude: 36.2605, Longitude: 59.6168},
	{ID: "isfahan", Name: "Isfahan", NameFa: "اصفهان", Province: "Isfahan", Latitude: 32.6546, Longitude: 51.6680},
	{ID: "karaj", Name: "Karaj", NameFa: "کرج", Province: "Alborz", Latitude: 35.8355, Longitude: 50.9915},
	{ID: "shiraz", Name: "Shiraz", NameFa: "شیراز", Province: "Fars", Latitude: 29.5918, Longitude: 52.5837},
	{ID: "tabriz", Name: "Tabriz", NameFa: "تبریز", Province: "East Azerbaijan", Latitude: 38.0962, Longitude: 46.2738},
	{ID: "qom", Name: "Qom", NameFa: "قم", Province: "Qom", Latitude: 34.6401, Longitude: 50.8764},
	{ID: "ahvaz", Name: "Ahvaz", NameFa: "اهواز", Province: "Khuzestan", Latitude: 31.3183, Longitude: 48.6706},
	{ID: "kermanshah", Name: "Kermanshah", NameFa: "کرمانشاه", Province: "Kermanshah", Latitude: 34.3142, Longitude: 47.0650},
	{ID: "urmia", Name: "Urmia", NameFa: "ارومیه", Province: "West Azerbaijan", Latitude: 37.5527, Longitude: 45.0761},
	{ID: "rasht", Name: "Rasht", NameFa: "رشت", Province: "Gilan", Latitude: 37.2808, Longitude: 49.5832},
	{ID: "zahedan", Name: "Zahedan", NameFa: "زاهدان", Province: "Sistan and Baluchestan", Latitude: 29.4963, Longitude: 60.8629},
	{ID: "hamadan", Name: "Hamadan", NameFa: "همدان", Province: "Hamadan", Latitude: 34.7983, Longitude: 48.5148},
	{ID: "kerman", Name: "Kerman", NameFa: "کرمان", Province: "Kerman", Latitude: 30.2839, Longitude: 57.0834},
	{ID: "yazd", Name: "Yazd", NameFa: "یزد", Province: "Yazd", Latitude: 31.8974, Longitude: 54.3569},
	{ID: "ardabil", Name: "Ardabil", NameFa: "اردبیل", Province: "Ardabil", Latitude: 38.2498, Longitude: 48.2933},
	{ID: "bandar-abbas", Name: "Bandar Abbas", NameFa: "بندر عباس", Province: "Hormozgan", Latitude: 27.1832, Longitude: 56.2666},
	{ID: "arak", Name: "Arak", NameFa: "اراک", Province: "Markazi", Latitude: 34.0917, Longitude: 49.6892},
	{ID: "sari", Name: "Sari", NameFa: "ساری", Province: "Mazandaran", Latitude: 36.5633, Longitude: 53.0601},
	{ID: "bushehr", Name: "Bushehr", NameFa: "بوشهر", Province: "Bushehr", Latitude: 28.9234, Longitude: 50.8203},
	{ID: "birjand", Name: "Birjand", NameFa: "بیرجند", Province: "South Khorasan", Latitude: 32.8663, Longitude: 59.2211},
	{ID: "bojnord", Name: "Bojnord", NameFa: "بجنورد", Province: "North Khorasan", Latitude: 37.4747, Longitude: 57.3290},
	{ID: "ilam", Name: "Ilam", NameFa: "ایلام", Province: "Ilam", Latitude: 33.6374, Longitude: 46.4227},
	{ID: "sanandaj", Name: "Sanandaj", NameFa: "سنندج", Province: "Kurdistan", Latitude: 35.3113, Longitude: 46.9960},
	{ID: "semnan", Name: "Semnan", NameFa: "سمنان", Province: "Semnan", Latitude: 35.5729, Longitude: 53.3971},
	{ID: "shahrekord", Name: "Shahrekord", NameFa: "شهرکرد", Province: "Chaharmahal and Bakhtiari", Latitude: 32.3256, Longitude: 50.8644},
	{ID: "yasuj", Name: "Yasuj", NameFa: "یاسوج", Province: "Kohgiluyeh and Boyer-Ahmad", Latitude: 30.6682, Longitude: 51.5880},
	{ID: "khorramabad", Name: "Khorramabad", NameFa: "خرم آباد", Province: "Lorestan", Latitude: 33.4878, Longitude: 48.3558},
	{ID: "gorgan", Name: "Gorgan", NameFa: "گرگان", Province: "Golestan", Latitude: 36.8427, Longitude: 54.4432},
	{ID: "qazvin", Name: "Qazvin", NameFa: "قزوین", Province: "Qazvin", Latitude: 36.2797, Longitude: 50.0049},
	{ID: "zanjan", Name: "Zanjan", NameFa: "زنجان", Province: "Zanjan", Latitude: 36.6736, Longitude: 48.4787},
}

var cityByID = make(map[string]City, len(cities))

func init() {
	sort.Slice(cities, func(i, j int) bool {
		return strings.ToLower(cities[i].Name) < strings.ToLower(cities[j].Name)
	})
	for _, city := range cities {
		cityByID[city.ID] = city
	}
}

func findCity(id string) (City, bool) {
	city, ok := cityByID[strings.ToLower(strings.TrimSpace(id))]
	return city, ok
}
