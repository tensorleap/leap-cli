# ReportSamples

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Intro** | Pointer to **string** |  | [optional] 
**Layout** | [**ReportSamplesLayout**](ReportSamplesLayout.md) |  | 
**ViewLabels** | **[]string** |  | 
**Items** | [**[]ReportSample**](ReportSample.md) |  | 

## Methods

### NewReportSamples

`func NewReportSamples(layout ReportSamplesLayout, viewLabels []string, items []ReportSample, ) *ReportSamples`

NewReportSamples instantiates a new ReportSamples object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportSamplesWithDefaults

`func NewReportSamplesWithDefaults() *ReportSamples`

NewReportSamplesWithDefaults instantiates a new ReportSamples object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntro

`func (o *ReportSamples) GetIntro() string`

GetIntro returns the Intro field if non-nil, zero value otherwise.

### GetIntroOk

`func (o *ReportSamples) GetIntroOk() (*string, bool)`

GetIntroOk returns a tuple with the Intro field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntro

`func (o *ReportSamples) SetIntro(v string)`

SetIntro sets Intro field to given value.

### HasIntro

`func (o *ReportSamples) HasIntro() bool`

HasIntro returns a boolean if a field has been set.

### GetLayout

`func (o *ReportSamples) GetLayout() ReportSamplesLayout`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *ReportSamples) GetLayoutOk() (*ReportSamplesLayout, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *ReportSamples) SetLayout(v ReportSamplesLayout)`

SetLayout sets Layout field to given value.


### GetViewLabels

`func (o *ReportSamples) GetViewLabels() []string`

GetViewLabels returns the ViewLabels field if non-nil, zero value otherwise.

### GetViewLabelsOk

`func (o *ReportSamples) GetViewLabelsOk() (*[]string, bool)`

GetViewLabelsOk returns a tuple with the ViewLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewLabels

`func (o *ReportSamples) SetViewLabels(v []string)`

SetViewLabels sets ViewLabels field to given value.


### GetItems

`func (o *ReportSamples) GetItems() []ReportSample`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *ReportSamples) GetItemsOk() (*[]ReportSample, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *ReportSamples) SetItems(v []ReportSample)`

SetItems sets Items field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


