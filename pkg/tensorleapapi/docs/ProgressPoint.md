# ProgressPoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VersionId** | **string** |  | 
**State** | Pointer to [**ProgressState**](ProgressState.md) |  | [optional] 
**Flagged** | **bool** |  | 
**Gap** | Pointer to **float64** |  | [optional] 
**Metric** | Pointer to **string** |  | [optional] 
**Closed** | Pointer to **float64** |  | [optional] 
**Samples** | Pointer to **float64** |  | [optional] 
**Fix** | Pointer to [**ProgressText**](ProgressText.md) |  | [optional] 

## Methods

### NewProgressPoint

`func NewProgressPoint(versionId string, flagged bool, ) *ProgressPoint`

NewProgressPoint instantiates a new ProgressPoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressPointWithDefaults

`func NewProgressPointWithDefaults() *ProgressPoint`

NewProgressPointWithDefaults instantiates a new ProgressPoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersionId

`func (o *ProgressPoint) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *ProgressPoint) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *ProgressPoint) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.


### GetState

`func (o *ProgressPoint) GetState() ProgressState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ProgressPoint) GetStateOk() (*ProgressState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ProgressPoint) SetState(v ProgressState)`

SetState sets State field to given value.

### HasState

`func (o *ProgressPoint) HasState() bool`

HasState returns a boolean if a field has been set.

### GetFlagged

`func (o *ProgressPoint) GetFlagged() bool`

GetFlagged returns the Flagged field if non-nil, zero value otherwise.

### GetFlaggedOk

`func (o *ProgressPoint) GetFlaggedOk() (*bool, bool)`

GetFlaggedOk returns a tuple with the Flagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagged

`func (o *ProgressPoint) SetFlagged(v bool)`

SetFlagged sets Flagged field to given value.


### GetGap

`func (o *ProgressPoint) GetGap() float64`

GetGap returns the Gap field if non-nil, zero value otherwise.

### GetGapOk

`func (o *ProgressPoint) GetGapOk() (*float64, bool)`

GetGapOk returns a tuple with the Gap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGap

`func (o *ProgressPoint) SetGap(v float64)`

SetGap sets Gap field to given value.

### HasGap

`func (o *ProgressPoint) HasGap() bool`

HasGap returns a boolean if a field has been set.

### GetMetric

`func (o *ProgressPoint) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ProgressPoint) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ProgressPoint) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ProgressPoint) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetClosed

`func (o *ProgressPoint) GetClosed() float64`

GetClosed returns the Closed field if non-nil, zero value otherwise.

### GetClosedOk

`func (o *ProgressPoint) GetClosedOk() (*float64, bool)`

GetClosedOk returns a tuple with the Closed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosed

`func (o *ProgressPoint) SetClosed(v float64)`

SetClosed sets Closed field to given value.

### HasClosed

`func (o *ProgressPoint) HasClosed() bool`

HasClosed returns a boolean if a field has been set.

### GetSamples

`func (o *ProgressPoint) GetSamples() float64`

GetSamples returns the Samples field if non-nil, zero value otherwise.

### GetSamplesOk

`func (o *ProgressPoint) GetSamplesOk() (*float64, bool)`

GetSamplesOk returns a tuple with the Samples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamples

`func (o *ProgressPoint) SetSamples(v float64)`

SetSamples sets Samples field to given value.

### HasSamples

`func (o *ProgressPoint) HasSamples() bool`

HasSamples returns a boolean if a field has been set.

### GetFix

`func (o *ProgressPoint) GetFix() ProgressText`

GetFix returns the Fix field if non-nil, zero value otherwise.

### GetFixOk

`func (o *ProgressPoint) GetFixOk() (*ProgressText, bool)`

GetFixOk returns a tuple with the Fix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFix

`func (o *ProgressPoint) SetFix(v ProgressText)`

SetFix sets Fix field to given value.

### HasFix

`func (o *ProgressPoint) HasFix() bool`

HasFix returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


