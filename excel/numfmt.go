package excel

import "github.com/xuri/nfp"

type CultureName byte

var supportedTokenTypes = []string{nfp.TokenTypeAlignment, nfp.TokenSubTypeCurrencyString, nfp.TokenSubTypeLanguageInfo, nfp.TokenTypeColor, nfp.TokenTypeCurrencyLanguage, nfp.TokenTypeDateTimes, nfp.TokenTypeDecimalPoint, nfp.TokenTypeDenominator, nfp.TokenTypeDigitalPlaceHolder, nfp.TokenTypeElapsedDateTimes, nfp.TokenTypeExponential, nfp.TokenTypeFraction, nfp.TokenTypeGeneral, nfp.TokenTypeHashPlaceHolder, nfp.TokenTypeLiteral, nfp.TokenTypePercent, nfp.TokenTypeRepeatsChar, nfp.TokenTypeSwitchArgument, nfp.TokenTypeTextPlaceHolder, nfp.TokenTypeThousandsSeparator, nfp.TokenTypeZeroPlaceHolder}

var supportedNumberTokenTypes = []string{nfp.TokenTypeDenominator, nfp.TokenTypeDigitalPlaceHolder, nfp.TokenTypeExponential, nfp.TokenTypeFraction, nfp.TokenTypeHashPlaceHolder, nfp.TokenTypePercent, nfp.TokenTypeZeroPlaceHolder}

func (f *File) checkDateTimePattern() error {
	for _, pattern := range []string{f.options.LongDatePattern, f.options.LongTimePattern, f.options.ShortDatePattern} {
		p := nfp.NumberFormatParser()
		for _, section := range p.Parse(pattern) {
			for _, token := range section.Items {
				if inStrSlice(supportedTokenTypes, token.TType, false) == -1 || inStrSlice(supportedNumberTokenTypes, token.TType, false) != -1 {
					return ErrUnsupportedNumberFormat
				}
			}
		}
	}
	return nil
}
