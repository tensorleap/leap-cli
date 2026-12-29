# ProgressText

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Text** | **string** |  | 
**By** | **string** |  | 
**At** | **time.Time** |  | 
**Stale** | **bool** |  | 

## Methods

### NewProgressText

`func NewProgressText(text string, by string, at time.Time, stale bool, ) *ProgressText`

NewProgressText instantiates a new ProgressText object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressTextWithDefaults

`func NewProgressTextWithDefaults() *ProgressText`

NewProgressTextWithDefaults instantiates a new ProgressText object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetText

`func (o *ProgressText) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *ProgressText) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *ProgressText) SetText(v string)`

SetText sets Text field to given value.


### GetBy

`func (o *ProgressText) GetBy() string`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *ProgressText) GetByOk() (*string, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *ProgressText) SetBy(v string)`

SetBy sets By field to given value.


### GetAt

`func (o *ProgressText) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *ProgressText) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *ProgressText) SetAt(v time.Time)`

SetAt sets At field to given value.


### GetStale

`func (o *ProgressText) GetStale() bool`

GetStale returns the Stale field if non-nil, zero value otherwise.

### GetStaleOk

`func (o *ProgressText) GetStaleOk() (*bool, bool)`

GetStaleOk returns a tuple with the Stale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStale

`func (o *ProgressText) SetStale(v bool)`

SetStale sets Stale field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


