package excel

type attrValInt struct {
	Val *int `xml:"val,attr"`
}

type attrValFloat struct {
	Val *float64 `xml:"val,attr"`
}

type xlsxCTTextFont struct {
	Typeface    string `xml:"typeface,attr"`
	Panose      string `xml:"panose,attr,omitempty"`
	PitchFamily string `xml:"pitchFamily,attr,omitempty"`
	Charset     string `xml:"Charset,attr,omitempty"`
}

type aRPr struct {
	AltLang    string          `xml:"altLang,attr,omitempty"`
	B          bool            `xml:"b,attr"`
	Baseline   int             `xml:"baseline,attr"`
	Bmk        string          `xml:"bmk,attr,omitempty"`
	Cap        string          `xml:"cap,attr,omitempty"`
	Dirty      bool            `xml:"dirty,attr,omitempty"`
	Err        bool            `xml:"err,attr,omitempty"`
	I          bool            `xml:"i,attr"`
	Kern       int             `xml:"kern,attr"`
	Kumimoji   bool            `xml:"kumimoji,attr,omitempty"`
	Lang       string          `xml:"lang,attr,omitempty"`
	NoProof    bool            `xml:"noProof,attr,omitempty"`
	NormalizeH bool            `xml:"normalizeH,attr,omitempty"`
	SmtClean   bool            `xml:"smtClean,attr,omitempty"`
	SmtID      uint64          `xml:"smtId,attr,omitempty"`
	Spc        int             `xml:"spc,attr"`
	Strike     string          `xml:"strike,attr,omitempty"`
	Sz         float64         `xml:"sz,attr,omitempty"`
	U          string          `xml:"u,attr,omitempty"`
	SolidFill  *aSolidFill     `xml:"a:solidFill"`
	Latin      *xlsxCTTextFont `xml:"a:latin"`
	Ea         *aEa            `xml:"a:ea"`
	Cs         *aCs            `xml:"a:cs"`
}

type aEndParaRPr struct {
	Lang    string `xml:"lang,attr"`
	AltLang string `xml:"altLang,attr,omitempty"`
	Sz      int    `xml:"sz,attr,omitempty"`
}

type aBodyPr struct {
	Anchor           string  `xml:"anchor,attr,omitempty"`
	AnchorCtr        bool    `xml:"anchorCtr,attr"`
	Rot              int     `xml:"rot,attr"`
	BIns             float64 `xml:"bIns,attr,omitempty"`
	CompatLnSpc      bool    `xml:"compatLnSpc,attr,omitempty"`
	ForceAA          bool    `xml:"forceAA,attr,omitempty"`
	FromWordArt      bool    `xml:"fromWordArt,attr,omitempty"`
	HorzOverflow     string  `xml:"horzOverflow,attr,omitempty"`
	LIns             float64 `xml:"lIns,attr,omitempty"`
	NumCol           int     `xml:"numCol,attr,omitempty"`
	RIns             float64 `xml:"rIns,attr,omitempty"`
	RtlCol           bool    `xml:"rtlCol,attr,omitempty"`
	SpcCol           int     `xml:"spcCol,attr,omitempty"`
	SpcFirstLastPara bool    `xml:"spcFirstLastPara,attr"`
	TIns             float64 `xml:"tIns,attr,omitempty"`
	Upright          bool    `xml:"upright,attr,omitempty"`
	Vert             string  `xml:"vert,attr,omitempty"`
	VertOverflow     string  `xml:"vertOverflow,attr,omitempty"`
	Wrap             string  `xml:"wrap,attr,omitempty"`
}

type aSolidFill struct {
	SchemeClr *aSchemeClr `xml:"a:schemeClr"`
	SrgbClr   *aSrgbClr   `xml:"a:srgbClr"`
}

type aP struct {
	PPr        *aPPr        `xml:"a:pPr"`
	R          *aR          `xml:"a:r"`
	EndParaRPr *aEndParaRPr `xml:"a:endParaRPr"`
}

type aSchemeClr struct {
	Val    string      `xml:"val,attr,omitempty"`
	LumMod *attrValInt `xml:"a:lumMod"`
	LumOff *attrValInt `xml:"a:lumOff"`
}

type aR struct {
	RPr aRPr   `xml:"a:rPr,omitempty"`
	T   string `xml:"a:t,omitempty"`
}

type attrValBool struct {
	Val *bool `xml:"val,attr"`
}

type aCs struct {
	Typeface string `xml:"typeface,attr"`
}

type aSrgbClr struct {
	Val      *string     `xml:"val,attr"`
	Tint     *attrValInt `xml:"a:tint"`
	Shade    *attrValInt `xml:"a:shade"`
	Comp     *attrValInt `xml:"a:comp"`
	Inv      *attrValInt `xml:"a:inv"`
	Gray     *attrValInt `xml:"a:gray"`
	Alpha    *attrValInt `xml:"a:alpha"`
	AlphaOff *attrValInt `xml:"a:alphaOff"`
	AlphaMod *attrValInt `xml:"a:alphaMod"`
	Hue      *attrValInt `xml:"a:hue"`
	HueOff   *attrValInt `xml:"a:hueOff"`
	HueMod   *attrValInt `xml:"a:hueMod"`
	Sat      *attrValInt `xml:"a:sat"`
	SatOff   *attrValInt `xml:"a:satOff"`
	SatMod   *attrValInt `xml:"a:satMod"`
	Lum      *attrValInt `xml:"a:lum"`
	LumOff   *attrValInt `xml:"a:lumOff"`
	LumMod   *attrValInt `xml:"a:lumMod"`
	Red      *attrValInt `xml:"a:red"`
	RedOff   *attrValInt `xml:"a:redOff"`
	RedMod   *attrValInt `xml:"a:redMod"`
	Green    *attrValInt `xml:"a:green"`
	GreenOff *attrValInt `xml:"a:greenOff"`
	GreenMod *attrValInt `xml:"a:greenMod"`
	Blue     *attrValInt `xml:"a:blue"`
	BlueOff  *attrValInt `xml:"a:blueOff"`
	BlueMod  *attrValInt `xml:"a:blueMod"`
	Gamma    *attrValInt `xml:"a:gamma"`
	InvGamma *attrValInt `xml:"a:invGamma"`
}

type aEa struct {
	Typeface string `xml:"typeface,attr"`
}

type attrValString struct {
	Val *string `xml:"val,attr"`
}

type aPPr struct {
	DefRPr aRPr `xml:"a:defRPr"`
}
