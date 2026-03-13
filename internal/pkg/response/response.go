package response

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ErrorCode int

const (
	ErrorCodeOk ErrorCode = 0

	baseCodeBadRequest                  = http.StatusBadRequest * 100
	ErrorCodeWrongPassword              = baseCodeBadRequest
	ErrorCodeParseText        ErrorCode = baseCodeBadRequest + 01
	ErrorCodeParseRes         ErrorCode = baseCodeBadRequest + 02
	ErrorCodeParsePath        ErrorCode = baseCodeBadRequest + 03
	ErrorCodeParameterInvalid ErrorCode = baseCodeBadRequest + 04
	ErrorCodeNotSupport       ErrorCode = baseCodeBadRequest + 05
	ErrorCodeBadAccess        ErrorCode = baseCodeBadRequest + 06
	ErrorCodeLicenseCheckFail ErrorCode = baseCodeBadRequest + 07

	baseCodeNotFound            = http.StatusNotFound * 100
	ErrorCodeNotFound ErrorCode = baseCodeNotFound + 00

	baseCodeConflict                = http.StatusConflict * 100
	ErrorCodeConflictRes  ErrorCode = baseCodeConflict + 01
	ErrorCodeConflictName ErrorCode = baseCodeConflict + 02

	baseCodeInternalServer            = http.StatusInternalServerError * 100
	ErrorCodeInternalServer ErrorCode = baseCodeInternalServer + 00
	ErrorCodeAddRes         ErrorCode = baseCodeInternalServer + 01
	ErrorCodeRemoveRes      ErrorCode = baseCodeInternalServer + 02
	ErrorCodeQueryRes       ErrorCode = baseCodeInternalServer + 03
	ErrorCodeUpdateRes      ErrorCode = baseCodeInternalServer + 04
	ErrorCodeThirdParty     ErrorCode = baseCodeInternalServer + 05

	baseCodeServiceUnavailable           = http.StatusServiceUnavailable * 100
	ErrorCodeOverload          ErrorCode = baseCodeServiceUnavailable + 01
)

var defaultMsg = map[int]string{
	int(ErrorCodeWrongPassword):    "密码错误",
	int(ErrorCodeParseText):        "解析参数不正确",
	int(ErrorCodeParseRes):         "解析上传资源失败",
	int(ErrorCodeParsePath):        "解析路径信息失败",
	int(ErrorCodeParameterInvalid): "参数校验失败",
	int(ErrorCodeNotFound):         "资源不存在",
	int(ErrorCodeNotSupport):       "不支持的操作",
	int(ErrorCodeBadAccess):        "错误的访问或无权限",
	int(ErrorCodeLicenseCheckFail): "许可证校验失败",
	int(ErrorCodeConflictRes):      "业务资源冲突",
	int(ErrorCodeConflictName):     "资源名称冲突",
	int(ErrorCodeInternalServer):   "服务器内部错误",
	int(ErrorCodeAddRes):           "增加业务资源失败",
	int(ErrorCodeRemoveRes):        "移除业务资源失败",
	int(ErrorCodeQueryRes):         "查询业务资源失败",
	int(ErrorCodeUpdateRes):        "更新业务资源失败",
	int(ErrorCodeThirdParty):       "调用第三方服务失败",
	int(ErrorCodeOverload):         "服务端负载过高，无法响应",
}

type BaseResponse struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Err  string `json:"err"`
	Msg  string `json:"msg"`
}

func newBaseResponse(code ErrorCode, data any, err string, msg string) *BaseResponse {
	return &BaseResponse{Code: int(code), Data: data, Err: err, Msg: msg}
}

func newOkResponse(data any) *BaseResponse {
	okCode := ErrorCodeOk
	return newBaseResponse(okCode, data, "", "")
}

func newOkResponseNoData() *BaseResponse {
	okCode := ErrorCodeOk
	return newBaseResponse(okCode, struct{}{}, "", "")
}

func newErrResponse(code ErrorCode, err string, msg string) *BaseResponse {
	return &BaseResponse{Code: int(code), Data: nil, Err: err, Msg: msg}
}

type FileType string

const (
	FileTypePdf  FileType = "application/pdf"
	FileTypeJpg  FileType = "image/jpeg"
	FileTypePng  FileType = "image/png"
	FileTypeXlsx FileType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	FileTypeTxt  FileType = "text/plain; charset=utf-8"
	FileTypeCsv  FileType = "text/csv"
	FileTypeZip  FileType = "application/zip"
	FileTypeYaml FileType = "application/x-yaml"
)

func Download(ctx *gin.Context, fileType FileType, fileName string, file []byte) {
	if fileName == "" {
		fileName = "download"
	}
	ext := getExtensionByFileType(fileType)
	if filepath.Ext(fileName) == "" {
		fileName = fileName + ext
	}
	encodedFileName := url.QueryEscape(fileName)
	ctx.Header("Content-Description", "File Transfer")
	ctx.Header("Content-Transfer-Encoding", "binary")
	ctx.Header("Content-Disposition", "attachment; filename="+fileName+"; filename*=UTF-8''"+encodedFileName)
	ctx.Header("Content-Type", string(fileType))
	ctx.Header("Content-Length", strconv.Itoa(len(file)))
	ctx.Data(http.StatusOK, string(fileType), file)
}

func getExtensionByFileType(fileType FileType) string {
	switch fileType {
	case FileTypePdf:
		return ".pdf"
	case FileTypeJpg:
		return ".jpg"
	case FileTypePng:
		return ".png"
	case FileTypeXlsx:
		return ".xlsx"
	case FileTypeTxt:
		return ".txt"
	case FileTypeCsv:
		return ".csv"
	case FileTypeZip:
		return ".zip"
	case FileTypeYaml:
		return ".yaml"
	default:
		return ".bin"
	}
}

func Ok(ctx *gin.Context, data any) {
	response := newOkResponse(data)
	httpResponse(ctx, http.StatusOK, response)
}

func ErrWithData(ctx *gin.Context, code ErrorCode, data any) {
	response := newBaseResponse(code, data, "", getMsg(code))
	httpResponse(ctx, http.StatusOK, response)
}

func OkNoData(ctx *gin.Context) {
	response := newOkResponseNoData()
	httpResponse(ctx, http.StatusOK, response)
}

func Err(ctx *gin.Context, code ErrorCode, err string) {
	httpStatus := getHttpStatusCode(code)
	response := newErrResponse(code, err, getMsg(code))
	httpResponse(ctx, httpStatus, response)
}

func ErrNoErr(ctx *gin.Context, code ErrorCode) {
	httpStatus := getHttpStatusCode(code)
	response := newErrResponse(code, "", getMsg(code))
	httpResponse(ctx, httpStatus, response)
}

func ErrWithMsg(ctx *gin.Context, code ErrorCode, err string, msg string) {
	httpStatus := getHttpStatusCode(code)
	response := newErrResponse(code, err, msg)
	httpResponse(ctx, httpStatus, response)
}

func httpResponse(ctx *gin.Context, httpStatus int, jsonData any) {
	ctx.JSON(httpStatus, jsonData)
}

func getMsg(code ErrorCode) string {
	if m, ok := defaultMsg[int(code)]; ok {
		return m
	}
	return ""
}

func getHttpStatusCode(_ ErrorCode) int {
	return http.StatusOK
}
