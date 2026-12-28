# ReportGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** |  | 
**Kind** | Pointer to [**ScatterInsightType**](ScatterInsightType.md) |  | [optional] 
**Count** | Pointer to **string** |  | [optional] 
**Meaning** | Pointer to **string** |  | [optional] 
**Findings** | [**[]ReportFinding**](ReportFinding.md) |  | 

## Methods

### NewReportGroup

`func NewReportGroup(title string, findings []ReportFinding, ) *ReportGroup`

NewReportGroup instantiates a new ReportGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportGroupWithDefaults

`func NewReportGroupWithDefaults() *ReportGroup`

NewReportGroupWithDefaults instantiates a new ReportGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ReportGroup) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ReportGroup) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ReportGroup) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetKind

`func (o *ReportGroup) GetKind() ScatterInsightType`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *ReportGroup) GetKindOk() (*ScatterInsightType, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *ReportGroup) SetKind(v ScatterInsightType)`

SetKind sets Kind field to given value.

### HasKind

`func (o *ReportGroup) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetCount

`func (o *ReportGroup) GetCount() string`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *ReportGroup) GetCountOk() (*string, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *ReportGroup) SetCount(v string)`

SetCount sets Count field to given value.

### HasCount

`func (o *ReportGroup) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetMeaning

`func (o *ReportGroup) GetMeaning() string`

GetMeaning returns the Meaning field if non-nil, zero value otherwise.

### GetMeaningOk

`func (o *ReportGroup) GetMeaningOk() (*string, bool)`

GetMeaningOk returns a tuple with the Meaning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeaning

`func (o *ReportGroup) SetMeaning(v string)`

SetMeaning sets Meaning field to given value.

### HasMeaning

`func (o *ReportGroup) HasMeaning() bool`

HasMeaning returns a boolean if a field has been set.

### GetFindings

`func (o *ReportGroup) GetFindings() []ReportFinding`

GetFindings returns the Findings field if non-nil, zero value otherwise.

### GetFindingsOk

`func (o *ReportGroup) GetFindingsOk() (*[]ReportFinding, bool)`

GetFindingsOk returns a tuple with the Findings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFindings

`func (o *ReportGroup) SetFindings(v []ReportFinding)`

SetFindings sets Findings field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


