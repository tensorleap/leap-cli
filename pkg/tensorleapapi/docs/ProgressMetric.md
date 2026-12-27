# ProgressMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | [**ComparisonField**](ComparisonField.md) |  | 
**Value** | Pointer to **float64** |  | [optional] 

## Methods

### NewProgressMetric

`func NewProgressMetric(field ComparisonField, ) *ProgressMetric`

NewProgressMetric instantiates a new ProgressMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressMetricWithDefaults

`func NewProgressMetricWithDefaults() *ProgressMetric`

NewProgressMetricWithDefaults instantiates a new ProgressMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *ProgressMetric) GetField() ComparisonField`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ProgressMetric) GetFieldOk() (*ComparisonField, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ProgressMetric) SetField(v ComparisonField)`

SetField sets Field field to given value.


### GetValue

`func (o *ProgressMetric) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ProgressMetric) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ProgressMetric) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *ProgressMetric) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


