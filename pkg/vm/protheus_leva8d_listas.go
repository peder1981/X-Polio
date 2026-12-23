package vm

// Métodos legítimos sem efeito no X-Polio, por classe nativa. Saíram da
// documentação das classes e do uso real (métodos chamados nos fontes); o
// que não está aqui nem tem case próprio dá o erro medido de método
// inexistente (Cannot find method CLASSE:METODO, GenCode 13).
// ponytail: listas fechadas; método legítimo que faltar vira erro — some o
// nome aqui (ou implemente) quando aparecer.

// telaComum: o que todo controle visual aceita e que a tela web não precisa.
var telaComum = []string{"REFRESH", "HIDE", "SHOW", "SETFOCUS", "ENABLE", "DISABLE", "END", "SETCSS"}

func comTela(nomes ...string) map[string]bool { return metodos(append(nomes, telaComum...)...) }

var (
	tFontSemEfeito   = metodos("END")
	tButtonSemEfeito = comTela("SETPOPUPMENU", "SETTEXT", "FREE")
	tBrushSemEfeito  = metodos("END")

	// MsNewProcess: a régua não aparece fora da tela.
	msNewProcSemEfeito = metodos("SETREGUA1", "SETREGUA2", "INCREGUA1", "INCREGUA2")
	// TNewProcess (wfNewProc): régua e log da tela de processamento.
	tNewProcSemEfeito = metodos("SETREGUA1", "SETREGUA2", "INCREGUA1", "INCREGUA2", "SAVELOG")

	// TMSPrinter/FWMsPrinter: configuração da impressora e códigos que o PDF
	// do X-Polio não desenha (DataMatrix, EAN13: sem codificador; QRCode tem
	// case próprio em protheus_print_native.go).
	printerSemEfeito = metodos("SETRESOLUTION", "SETMARGIN", "DATAMATRIX", "EAN13", "FWMSBAR",
		"END", "DESTROY", "DEACTIVATE", "SETPARM", "SETVIEWPDF", "SETCOPIES", "CANCEL", "SETDEVICE",
		"SETFONT", "SETPAGE", "SETSIZE", "SETLOMETRICMODE", "SETPIXELMODE", "SETFILE", "RESETPRINTER",
		"SAVEALLASJPEG", "SAVEASHTML")

	// FWMsExcel: estilo (fonte, cor, negrito, altura) — o XML sai no padrão.
	fwExcelSemEfeito = metodos("SETFONTSIZE", "SETFONT", "SETITALIC", "SETBOLD", "SETUNDERLINE",
		"SETFRCOLORHEADER", "SETBGCOLORHEADER", "SETHEADERBOLD", "SETHEADERFONT", "SETHEADERSIZEFONT",
		"SETHEADERITALIC", "SETHEADERUNDERLINE", "SETLINEFRCOLOR", "SETLINEBGCOLOR", "SET2LINEFRCOLOR",
		"SET2LINEBGCOLOR", "SETLINEFONT", "SETLINESIZEFONT", "SETLINEBOLD", "SETLINEITALIC",
		"SETLINEUNDERLINE", "SET2LINEFONT", "SET2LINESIZEFONT", "SET2LINEBOLD", "SET2LINEITALIC",
		"SET2LINEUNDERLINE", "SETTITLEFRCOLOR", "SETTITLEBGCOLOR", "SETTITLEFONT", "SETTITLESIZEFONT",
		"SETTITLEBOLD", "SETTITLEITALIC", "SETTITLEUNDERLINE", "SETTITLEHEIGHT", "SETHEADHEIGHT",
		"SETLINEHEIGHT", "SETFRGENERALCOLOR", "SETBGGENERALCOLOR", "SETCELBOLD", "SETCELFONT",
		"SETCELITALIC", "SETCELUNDERLINE", "SETCELSIZEFONT", "SETCELFRCOLOR", "SETCELBGCOLOR")

	// MsSelect e o seu oBrowse: a grade recarrega a cada tela.
	msSelectSemEfeito       = comTela("FORCEREFRESH")
	msSelectBrowseSemEfeito = comTela("RESET", "DEFAULT", "GOTOP", "GOBOTTOM", "GOUP", "GODOWN", "SKIP",
		"GOCOLUMN", "DRAWSELECT", "SETBLKBACKCOLOR", "SETBLKCOLOR")

	// FWBrowse/FWMarkBrowse: aparência, filtros de tela, relatório e
	// navegação; a grade do X-Polio recarrega a cada tela.
	fwBrowseSemEfeito = comTela("SETTEMPORARY", "DISABLEREPORT", "DISABLECONFIG", "DISABLESAVECONFIG",
		"DISABLESEEK", "DISABLEFILTER", "DISABLELOCATE", "DISABLEDETAILS", "SETWALKTHRU", "SETAMBIENTE",
		"GOTOP", "GOBOTTOM", "GOUP", "GODOWN", "GOTO", "GOPOSITION", "SETSEEK", "SETUSEFILTER",
		"SETUSECASEFILTER", "SETUSECURSOR", "SETLOCATE", "SETDBFFILTER", "SETFIXEDBROWSE",
		"SETBLKBACKCOLOR", "SETBLKCOLOR", "SETFONTBROWSE", "SETITEMHEADERCLICK", "SETEDITCELL",
		"SETDOUBLECLICK", "SETLINEOK", "SETCHANGE", "SETINSERT", "SETDELETE", "SETFIELDFILTER",
		"ADDBUTTON", "EXECUTEFILTER", "UPDATEDETAILS", "UPDATEBROWSE", "DEACTIVATE", "DESTROY",
		"SETIGNOREAROTINA", "SETALLMARK", "SETAFTERMARK", "SETVALID", "SETMARK", "SETPROFILEID",
		"SETMAINPROC", "SETCACHEVIEW", "SETONLYFIELDS", "SETFIELDS", "ADDFILTER", "SETDATATABLE",
		"SETDATAARRAY", "SETDATAQUERY", "SETQUERYINDEX", "ADDMARKCOLUMNS", "SETSEMAPHORE",
		"SETLINECOLORS", "SETTITLE", "SETMENUDEF", "SETDETAILS")

	// FWBrwColumn: edição e aparência da célula, que a grade não tem.
	brwColumnSemEfeito = metodos("SETALIGN", "SETEDIT", "SETREADVAR", "SETVALID", "SETDOUBLECLICK",
		"SETIMAGE", "SETOPTIONS", "SETF3", "SETLINECOLOR", "SETREADONLY", "SETHEADERCLICK", "SETAUTOSIZE",
		"SETDELETE", "SETCOMBOBOX", "SETINITIALIZER", "SETVALIDATION", "REFRESH", "SETFOCUS")

	// FWMBrowse: só a aparência (o que muda o comportamento — botões,
	// colunas, filtros — continua sem tratamento e dá erro).
	fwMBrowseSemEfeito = comTela("SETATTACH", "SETOPENCHART", "SETAMBIENTE", "SETWALKTHRU", "SETLOCATE",
		"SETDETAILS", "SETSIZEBROWSE", "SETSIZEDETAILS", "SETCACHEVIEW", "DISABLEDETAILS", "SETCHECKLOOP",
		"SETVIEWSDEFAULT", "DISABLECONFIG", "DISABLEREPORT", "SETCHARTSDEFAULT", "SETINIWINDOW",
		"SETUSECASEFILTER", "SETUSEFILTER", "SETPROFILEID", "SETTOTALDEFAULT", "SETCANSAVEAREA",
		"SETIDVIEWDEFAULT", "SETTYPEMOVE", "SETFIXEDBROWSE", "SETSEEK", "DISABLESEEK", "DISABLEFILTER",
		"DISABLESAVECONFIG", "SETIDCHARTDEFAULT", "SETEDITDETAIL", "FORCEQUITBUTTON", "SETMAINPROC",
		"SETOWNER", "ADDLEGEND", "GOTOP", "GOBOTTOM", "GOTO", "DISABLELOCATE", "SETITEMHEADERCLICK",
		"SETTIMER", "UPDATEBROWSE")

	// MsGetDados/MsGetDB e TWBrowse/TCBrowse (o objeto também é o seu oBrowse).
	getDadosSemEfeito = comTela("DRAWSELECT", "SETBLKBACKCOLOR", "SETBLKCOLOR", "GOUP", "GODOWN")
	twBrowseSemEfeito = comTela("DRAWSELECT", "GOUP", "GODOWN", "SKIP", "SETHEADERIMAGE", "SETBLKCOLOR",
		"SETBLKBACKCOLOR", "SETFILTER", "RESET", "RESETLEN", "SETPOPUP", "ADDCOLUMN")

	// FWDialogModal e FWLayer: tamanho, posição e painéis da janela.
	modalSemEfeito = comTela("SETSIZE", "ENABLEALLCLIENT", "DEACTIVATE", "SETESCCLOSE", "CREATEFORMBAR",
		"ENABLEFORMBAR", "SETBACKGROUND", "SETCLOSEBUTTON", "SETPOS", "SETSUBTITLE", "SETTIMER", "SETFREECHILDREN")
	layerSemEfeito = metodos("ADDLINE", "ADDCOLLUMN", "ADDWINDOW", "SETCOLSPLIT", "SETLINESPLIT",
		"SETWINTITLE", "WINCHGSTATE", "SHOWLINE", "HIDELINE")

	// MsMGet/Enchoice.
	enchSemEfeito = comTela()

	// FWPrinterXlsx: sem printer.exe o Activate já falha; o resto monta a
	// planilha que não será gerada.
	prnXlsxSemEfeito = metodos("SETCELLSFORMATCONFIG", "SETVALUE", "SETFONTCONFIG", "ADDSHEET", "TOXLSX",
		"DEACTIVATE", "MERGECELLS", "SETCOLUMNSWIDTH", "SETFORMULA", "SETTEXT", "SETNUMBER", "SETDATE",
		"SETBOOLEAN", "RESETCELLSFORMAT")

	// TRPosition: o resto da configuração da posição.
	trPosSemEfeito = metodos("DESTROY", "END")

	// Controles visuais que o X-Polio não desenha (l6Ctl), por classe.
	l6CtlSemEfeito = map[string]map[string]bool{
		"TBTNBMP2":        comTela("SETPOPUPMENU"),
		"TMETER":          comTela("SET", "SETTOTAL"),
		"FWBREADCRUMB":    comTela("ACTIVATE", "SETPATH", "SETACTION", "DEACTIVATE"),
		"FWLEGEND":        comTela("ADD", "ACTIVATE", "VIEW", "DEACTIVATE"),
		"FWFORMCONTAINER": comTela("GETPANEL", "CREATEHORIZONTALBOX", "CREATEVERTICALBOX", "ACTIVATE", "DEACTIVATE"),
		"FWCHARTPIE": comTela("SETTITLE", "SETDATA", "SETLEGEND", "INIT", "ADDSERIE", "BUILD", "SAVETOPNG",
			"ACTIVATE", "DEACTIVATE", "SETSUBTITLE", "SETXTITLE", "SETYTITLE", "SETCOLORS", "SETANGLE",
			"SETGRID", "SETANIMATION", "SETEXPORT", "EXPORT"),
		"DBTREE": comTela("TREESEEK", "GETCARGO", "ADDITEM", "ENDTREE", "ADDTREE", "ADDTREEITEM",
			"BEGINUPDATE", "ENDUPDATE", "SETSCROLL", "PTCOLLAPSE", "CHANGEBMP", "PTSENDTREE", "GETPROMPT",
			"RESET", "PTREFRESH", "SETDISABLE", "SETENABLE", "DELITEM", "CHANGEPROMPT", "TOTAL", "SETFONT"),
		"XTREE":         comTela("ADDTREEITEM", "ADDTREE", "ENDTREE", "GETCARGO", "TREESEEK", "RESET"),
		"TSCROLLBAR":    comTela("SETRANGE", "SETPOS"),
		"TMDIFRAME":     comTela(),
		"TMDICHILD":     comTela(),
		"FWBRWRELATION": comTela("ADDRELATION", "ACTIVATE", "DEACTIVATE"),
	}
)
