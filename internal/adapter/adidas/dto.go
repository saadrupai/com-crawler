package adidas

import "encoding/json"

// The types below mirror only the fields we use from the adidas.jp JSON APIs.
// Everything else in the responses is ignored on purpose.

type listingResponse struct {
	Raw struct {
		ItemList struct {
			Count    int           `json:"count"`
			ViewSize int           `json:"viewSize"`
			Items    []listingItem `json:"items"`
		} `json:"itemList"`
	} `json:"raw"`
}

type listingItem struct {
	ProductID        string      `json:"productId"`
	ModelID          string      `json:"modelId"`
	Link             string      `json:"link"`
	Category         flexStrings `json:"category"`
	Sport            flexStrings `json:"sport"`
	ProductType      flexStrings `json:"productType"`
	EcomTechnologies flexStrings `json:"ecomTechnologies"`
}

type productResponse struct {
	ID          string `json:"id"`
	ModelNumber string `json:"model_number"`
	Name        string `json:"name"`
	MetaData    struct {
		Keywords string `json:"keywords"`
	} `json:"meta_data"`
	ViewList []struct {
		ImageURL string `json:"image_url"`
		VideoURL string `json:"video_url"`
	} `json:"view_list"`
	AttributeList struct {
		Category    flexStrings `json:"category"`
		Sport       flexStrings `json:"sport"`
		Gender      flexStrings `json:"gender"`
		SizeChartID string      `json:"size_chart_id"`
	} `json:"attribute_list"`
	BreadcrumbList []struct {
		Text string `json:"text"`
	} `json:"breadcrumb_list"`
	PricingInformation pricing `json:"pricing_information"`
	ProductDescription struct {
		Title    string   `json:"title"`
		Subtitle string   `json:"subtitle"`
		Text     string   `json:"text"`
		USPs     []string `json:"usps"`
	} `json:"product_description"`
	ProductLinkList []struct {
		Type               string  `json:"type"`
		ProductID          string  `json:"productId"`
		Name               string  `json:"name"`
		URL                string  `json:"url"`
		Image              string  `json:"image"`
		PricingInformation pricing `json:"pricing_information"`
	} `json:"product_link_list"`
}

type pricing struct {
	CurrentPrice  float64 `json:"currentPrice"`
	StandardPrice float64 `json:"standard_price"`
}

type availabilityResponse struct {
	VariationList []struct {
		Size               string `json:"size"`
		Availability       int    `json:"availability"`
		AvailabilityStatus string `json:"availability_status"`
	} `json:"variation_list"`
}

type sizeChartResponse struct {
	Sections []struct {
		Name      string `json:"name"`
		Component struct {
			Table [][]string `json:"table"`
		} `json:"component"`
	} `json:"sections"`
}

type ratingsResponse struct {
	OverallRating            float64 `json:"overallRating"`
	ReviewCount              int     `json:"reviewCount"`
	RecommendationPercentage *int    `json:"recommendationPercentage"`
	SecondaryRatings         []struct {
		ValueRange    int     `json:"valueRange"`
		Name          string  `json:"name"`
		Label         string  `json:"label"`
		AverageRating float64 `json:"averageRating"`
		MinLabel      label   `json:"minLabel"`
		MaxLabel      label   `json:"maxLabel"`
	} `json:"secondaryRatings"`
}

type label struct {
	Value string `json:"value"`
}

type reviewsResponse struct {
	TotalResults int `json:"totalResults"`
	Reviews      []struct {
		ID                    string `json:"id"`
		UserNickname          string `json:"userNickname"`
		Title                 string `json:"title"`
		Text                  string `json:"text"`
		SubmissionTime        string `json:"submissionTime"`
		IsRecommended         bool   `json:"isRecommended"`
		Rating                int    `json:"rating"`
		PositiveFeedbackCount int    `json:"positiveFeedbackCount"`
		NegativeFeedbackCount int    `json:"negativeFeedbackCount"`
	} `json:"reviews"`
}

// flexStrings accepts either a JSON string or an array of strings. Some
// attributes switch between the two shapes depending on the product.
type flexStrings []string

func (f *flexStrings) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		if one != "" {
			*f = flexStrings{one}
		}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err == nil {
		*f = many
		return nil
	}
	// Unknown shape (object, number): treat as absent rather than failing
	// the whole product for one optional attribute.
	return nil
}
