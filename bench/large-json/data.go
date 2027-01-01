package bench

// Benchmark is the San Francisco "citylots" GeoJSON FeatureCollection, dominated by
// deeply nested coordinate arrays.
//
// Every nested type is anonymous so that only Benchmark carries a generated
// UnmarshalJSON, which keeps the `type benchmarkStd Benchmark` baselines purely
// reflection-based. The nocopy strings alias the input, which the benchmark retains.
type Benchmark struct {
	Type     string `json:"type,nocopy"`
	Features []struct {
		Type       string `json:"type,nocopy"`
		Properties struct {
			MapBlkLot string `json:"MAPBLKLOT,nocopy"`
			BlkLot    string `json:"BLKLOT,nocopy"`
			BlockNum  string `json:"BLOCK_NUM,nocopy"`
			LotNum    string `json:"LOT_NUM,nocopy"`
			FromSt    string `json:"FROM_ST,nocopy"`
			ToSt      string `json:"TO_ST,nocopy"`
			Street    string `json:"STREET,nocopy"`
			StType    string `json:"ST_TYPE,nocopy"`
			OddEven   string `json:"ODD_EVEN,nocopy"`
		} `json:"properties"`
		Geometry struct {
			Type        string         `json:"type,nocopy"`
			Coordinates [][][3]float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}
