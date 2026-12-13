package entity

type Episode struct {
	ID           string  `json:"id"`
	DisplayName  string  `json:"displayName"`
	Description  string  `json:"description"`
	ImageURL     string  `json:"imageUrl"`
	SeriesID     string  `json:"seriesId"`
	SeasonID     *string `json:"seasonId,omitempty"`
	DisplayOrder int32   `json:"displayOrder"`

	// 以下は外部サービスから取得して付与する情報
	AdSlots               []int32  `json:"adSlots,omitempty"` // 広告(CM)の挿入位置 (秒)
	ViewCount             int64    `json:"viewCount,omitempty"`
	ViewRank              int32    `json:"viewRank,omitempty"`
	RecommendedEpisodeIDs []string `json:"recommendedEpisodeIds,omitempty"`
}

type Episodes []*Episode

type ListEpisodesResponse struct {
	Episodes Episodes    `json:"episodes"`
	Series   SeriesMulti `json:"series"`
	Seasons  Seasons     `json:"seasons"`
}

func (e Episodes) IDs() []string {
	ret := make([]string, 0, len(e))
	for i := range e {
		ret = append(ret, e[i].ID)
	}
	return ret
}

func (e Episodes) SeriesIDs() []string {
	ret := make([]string, 0, len(e))
	for i := range e {
		ret = append(ret, e[i].SeriesID)
	}
	return ret
}

func (e Episodes) SeasonIDs() []string {
	ret := make([]string, 0, len(e))
	for i := range e {
		ret = append(ret, *e[i].SeasonID)
	}
	return ret
}
