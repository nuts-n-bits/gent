// in linking 1, we gather all the imported files recursively and check if each imported symbol exists

package main

import (
	"fmt"
	"path/filepath"
)

type LnkErrorUnion struct {
	OneofReadfileErr     error                     `json:"oneofReadfileErr,omitempty"`
	OneofLexErr          *LnkLexErr                `json:"oneofLexErr,omitempty"`
	OneofParseErr        *LnkTokenErr1             `json:"oneofParseErr,omitempty"`
	OneofReservedNameErr *LnkTokenErr1             `json:"oneofReservedNameErr,omitempty"`
	OneofLcCollisionErr  *[]LcErrorTokenCollision  `json:"oneofLcCollisionErr,omitempty"`
	OneofUndefErr        *[]Token                  `json:"oneofUndefErr,omitempty"`
	OneofBadWireNameErr  *[]LcErrorIllegalWireName `json:"oneofBadWireNameErr,omitempty"`
}

type LnkLexErr struct {
	Pos int   `json:"pos"`
	Err error `json:"err"`
}

type LnkTokenErr1 struct {
	ErrToken Token `json:"errToken"`
	Err      error `json:"err"`
}

type LnkBallSingleProgram struct {
	FileAbsPath  string                       `json:"fileAbsPath"`  // The absolute path of the file that the LcProgram is generated from
	FileAbsDir   string                       `json:"fileAbsDir"`   // The absolute path of the directory of which the file resides
	Imports      map[string]LnkBallImportStmt `json:"imports"`      // Imports is keyed by ident string without normalization
	TopLevelDefs map[string]LcTypeExpr        `json:"topLevelDefs"` // these idents should be normalized to PascalCase
}

type LnkBallImportStmt struct {
	ImportSrcLocationString         Token  `json:"importSrcLocationString"`
	ImportedAsIdent                 Token  `json:"importedAsIdent"`
	ImportSrcLocationAbsoluteString string `json:"importSrcLocationAbsoluteString"`
}

type LnkBall struct {
	AllPrograms     map[string]LnkBallSingleProgram `json:"allPrograms"`     // AllPrograms is keyed by the absolute path of the program
	StartingProgram string                          `json:"startingProgram"` // StartingProgram is a string that points to the starting program in the AllPrograms map
}

// start: the starting path, which is a relative path (relative to current wdr) of the file
func lnkGatherSrcFiles(start string) (ret LnkBall, errFilePath string, lnkErr *LnkErrorUnion) {
	absStart, err := filepath.Abs(start)
	if err != nil {
		return LnkBall{}, start, &LnkErrorUnion{OneofReadfileErr: err}
	}
	lnkBall := LnkBall{AllPrograms: make(map[string]LnkBallSingleProgram, 0), StartingProgram: absStart}
	errFilePath, lnkErr = lnkGatherSrcFilesCore(absStart, &lnkBall)
	if lnkErr != nil {
		return LnkBall{}, errFilePath, lnkErr
	}
	return lnkBall, "", nil
}

// this function expects absolute path
func lnkGatherSrcFilesCore(currentFileAbs string, ball *LnkBall) (errFilePath string, lnkErr *LnkErrorUnion) {
	lcProg, lnkErr := lnkAbsPathToLcProgram(currentFileAbs)
	if lnkErr != nil {
		return currentFileAbs, lnkErr
	}
	modifiedImports := map[string]LnkBallImportStmt{}
	fileAbsDir := filepath.Dir(currentFileAbs)
	for lcImportIdent, lcImport := range lcProg.Imports {
		absImportPath := ""
		if filepath.IsAbs(lcImport.ImportSrcLocationString.Data) {
			absImportPath = lcImport.ImportSrcLocationString.Data
		} else {
			absImportPath = filepath.Join(fileAbsDir, lcImport.ImportSrcLocationString.Data)
		}
		modifiedImports[lcImportIdent] = LnkBallImportStmt{
			ImportSrcLocationString:         lcImport.ImportSrcLocationString,
			ImportedAsIdent:                 lcImport.ImportedAsIdent,
			ImportSrcLocationAbsoluteString: absImportPath,
		}
	}
	lnkProg := LnkBallSingleProgram{
		FileAbsPath:  currentFileAbs,
		FileAbsDir:   fileAbsDir,
		Imports:      modifiedImports,
		TopLevelDefs: lcProg.TopLevelDefs,
	}
	ball.AllPrograms[currentFileAbs] = lnkProg
	for _, lnkImport := range lnkProg.Imports {
		if _, has := ball.AllPrograms[lnkImport.ImportSrcLocationAbsoluteString]; has {
			continue
		}
		errFilePath, lnkErr := lnkGatherSrcFilesCore(lnkImport.ImportSrcLocationAbsoluteString, ball)
		if lnkErr != nil {
			return errFilePath, lnkErr
		}
	}
	return "", nil
}

func lnkAbsPathToLcProgram(pathStr string) (LcProgram, *LnkErrorUnion) {
	file, err := readFile(pathStr)
	if err != nil {
		return LcProgram{}, &LnkErrorUnion{OneofReadfileErr: err}
	}
	tokens, errI, err := lexTokenizer(file)
	if err != nil {
		return LcProgram{}, &LnkErrorUnion{OneofLexErr: &LnkLexErr{Pos: errI, Err: err}}
	}
	astProgram, errI, err := rdParseProgram(tokens)
	if err != nil {
		return LcProgram{}, &LnkErrorUnion{OneofParseErr: &LnkTokenErr1{ErrToken: tokens[errI], Err: err}}
	}
	errT, err := lcCheckProgram1Of3CheckReservedName(astProgram)
	if err != nil {
		return LcProgram{}, &LnkErrorUnion{OneofReservedNameErr: &LnkTokenErr1{ErrToken: *errT, Err: err}}
	}
	lcprog, collision, undef, badWireNames := lcCheckProgram2Of3CheckCollisionAndUndefinedAndBadWireName(astProgram)
	if len(collision) > 0 {
		return LcProgram{}, &LnkErrorUnion{OneofLcCollisionErr: &collision}
	}
	if len(undef) > 0 {
		return LcProgram{}, &LnkErrorUnion{OneofUndefErr: &undef}
	}
	if len(badWireNames) > 0 {
		return LcProgram{}, &LnkErrorUnion{OneofBadWireNameErr: &badWireNames}
	}
	return lcprog, nil
}

func (lnkErr LnkErrorUnion) ErrToStr() string {
	if lnkErr.OneofReadfileErr != nil {
		return lnkErr.OneofReadfileErr.Error()
	} else if lnkErr.OneofLexErr != nil {
		pos, err := lnkErr.OneofLexErr.Pos, lnkErr.OneofLexErr.Err
		return fmt.Sprintf("Lex error: at %d encountered error: %s", pos, err.Error())
	} else if lnkErr.OneofParseErr != nil {
		errTok, err := lnkErr.OneofParseErr.ErrToken, lnkErr.OneofParseErr.Err
		return fmt.Sprintf("Parse error: at token %s(%s)(%d-%d) encountered error: %s",
			errTok.Kind, errTok.Data, errTok.Start, errTok.End, err.Error())
	} else if lnkErr.OneofReservedNameErr != nil {
		errTok, err := lnkErr.OneofReservedNameErr.ErrToken, lnkErr.OneofReservedNameErr.Err
		return fmt.Sprintf("Reserved name: at token %s(%s)(%d-%d) encountered error: %s",
			errTok.Kind, errTok.Data, errTok.Start, errTok.End, err.Error())
	} else if lnkErr.OneofLcCollisionErr != nil {
		errs := lnkErr.OneofLcCollisionErr
		return fmt.Sprintf("%d collisions found", len(*errs))
	} else if lnkErr.OneofUndefErr != nil {
		errs := lnkErr.OneofUndefErr
		return fmt.Sprintf("%d undefs found", len(*errs))
	} else if lnkErr.OneofBadWireNameErr != nil {
		errs := lnkErr.OneofBadWireNameErr
		return fmt.Sprintf("%d bad wire names found", len(*errs))
	} else {
		panic("unreachable")
	}
}
