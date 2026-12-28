# ProgressCard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReportId** | **string** |  | 
**InsightId** | **string** |  | 
**ModelId** | **string** |  | 
**Title** | Pointer to **string** |  | [optional] 
**Finding** | Pointer to [**ReportFinding**](ReportFinding.md) |  | [optional] 

## Methods

### NewProgressCard

`func NewProgressCard(reportId string, insightId string, modelId string, ) *ProgressCard`

NewProgressCard instantiates a new ProgressCard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressCardWithDefaults

`func NewProgressCardWithDefaults() *ProgressCard`

NewProgressCardWithDefaults instantiates a new ProgressCard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReportId

`func (o *ProgressCard) GetReportId() string`

GetReportId returns the ReportId field if non-nil, zero value otherwise.

### GetReportIdOk

`func (o *ProgressCard) GetReportIdOk() (*string, bool)`

GetReportIdOk returns a tuple with the ReportId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportId

`func (o *ProgressCard) SetReportId(v string)`

SetReportId sets ReportId field to given value.


### GetInsightId

`func (o *ProgressCard) GetInsightId() string`

GetInsightId returns the InsightId field if non-nil, zero value otherwise.

### GetInsightIdOk

`func (o *ProgressCard) GetInsightIdOk() (*string, bool)`

GetInsightIdOk returns a tuple with the InsightId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsightId

`func (o *ProgressCard) SetInsightId(v string)`

SetInsightId sets InsightId field to given value.


### GetModelId

`func (o *ProgressCard) GetModelId() string`

GetModelId returns the ModelId field if non-nil, zero value otherwise.

### GetModelIdOk

`func (o *ProgressCard) GetModelIdOk() (*string, bool)`

GetModelIdOk returns a tuple with the ModelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelId

`func (o *ProgressCard) SetModelId(v string)`

SetModelId sets ModelId field to given value.


### GetTitle

`func (o *ProgressCard) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ProgressCard) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ProgressCard) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ProgressCard) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetFinding

`func (o *ProgressCard) GetFinding() ReportFinding`

GetFinding returns the Finding field if non-nil, zero value otherwise.

### GetFindingOk

`func (o *ProgressCard) GetFindingOk() (*ReportFinding, bool)`

GetFindingOk returns a tuple with the Finding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinding

`func (o *ProgressCard) SetFinding(v ReportFinding)`

SetFinding sets Finding field to given value.

### HasFinding

`func (o *ProgressCard) HasFinding() bool`

HasFinding returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


