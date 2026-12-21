# GetAnalysisReportResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Report** | [**AnalysisReport**](AnalysisReport.md) |  | 
**Content** | [**ReportContent**](ReportContent.md) |  | 

## Methods

### NewGetAnalysisReportResponse

`func NewGetAnalysisReportResponse(report AnalysisReport, content ReportContent, ) *GetAnalysisReportResponse`

NewGetAnalysisReportResponse instantiates a new GetAnalysisReportResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAnalysisReportResponseWithDefaults

`func NewGetAnalysisReportResponseWithDefaults() *GetAnalysisReportResponse`

NewGetAnalysisReportResponseWithDefaults instantiates a new GetAnalysisReportResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReport

`func (o *GetAnalysisReportResponse) GetReport() AnalysisReport`

GetReport returns the Report field if non-nil, zero value otherwise.

### GetReportOk

`func (o *GetAnalysisReportResponse) GetReportOk() (*AnalysisReport, bool)`

GetReportOk returns a tuple with the Report field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReport

`func (o *GetAnalysisReportResponse) SetReport(v AnalysisReport)`

SetReport sets Report field to given value.


### GetContent

`func (o *GetAnalysisReportResponse) GetContent() ReportContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *GetAnalysisReportResponse) GetContentOk() (*ReportContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *GetAnalysisReportResponse) SetContent(v ReportContent)`

SetContent sets Content field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


