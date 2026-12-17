# ReportSample

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Caption** | **string** |  | 
**SampleId** | Pointer to **string** |  | [optional] 
**Visualizers** | **[]string** |  | 
**Text** | Pointer to **string** |  | [optional] 

## Methods

### NewReportSample

`func NewReportSample(caption string, visualizers []string, ) *ReportSample`

NewReportSample instantiates a new ReportSample object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportSampleWithDefaults

`func NewReportSampleWithDefaults() *ReportSample`

NewReportSampleWithDefaults instantiates a new ReportSample object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCaption

`func (o *ReportSample) GetCaption() string`

GetCaption returns the Caption field if non-nil, zero value otherwise.

### GetCaptionOk

`func (o *ReportSample) GetCaptionOk() (*string, bool)`

GetCaptionOk returns a tuple with the Caption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaption

`func (o *ReportSample) SetCaption(v string)`

SetCaption sets Caption field to given value.


### GetSampleId

`func (o *ReportSample) GetSampleId() string`

GetSampleId returns the SampleId field if non-nil, zero value otherwise.

### GetSampleIdOk

`func (o *ReportSample) GetSampleIdOk() (*string, bool)`

GetSampleIdOk returns a tuple with the SampleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSampleId

`func (o *ReportSample) SetSampleId(v string)`

SetSampleId sets SampleId field to given value.

### HasSampleId

`func (o *ReportSample) HasSampleId() bool`

HasSampleId returns a boolean if a field has been set.

### GetVisualizers

`func (o *ReportSample) GetVisualizers() []string`

GetVisualizers returns the Visualizers field if non-nil, zero value otherwise.

### GetVisualizersOk

`func (o *ReportSample) GetVisualizersOk() (*[]string, bool)`

GetVisualizersOk returns a tuple with the Visualizers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualizers

`func (o *ReportSample) SetVisualizers(v []string)`

SetVisualizers sets Visualizers field to given value.


### GetText

`func (o *ReportSample) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *ReportSample) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *ReportSample) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *ReportSample) HasText() bool`

HasText returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


