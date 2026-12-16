# VersionStats

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Samples** | **float64** |  | 
**Fields** | **map[string]interface{}** | Construct a type with a set of properties K of type T | 
**GlobalKpis** | Pointer to **map[string]interface{}** | Construct a type with a set of properties K of type T | [optional] 

## Methods

### NewVersionStats

`func NewVersionStats(samples float64, fields map[string]interface{}, ) *VersionStats`

NewVersionStats instantiates a new VersionStats object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVersionStatsWithDefaults

`func NewVersionStatsWithDefaults() *VersionStats`

NewVersionStatsWithDefaults instantiates a new VersionStats object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSamples

`func (o *VersionStats) GetSamples() float64`

GetSamples returns the Samples field if non-nil, zero value otherwise.

### GetSamplesOk

`func (o *VersionStats) GetSamplesOk() (*float64, bool)`

GetSamplesOk returns a tuple with the Samples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamples

`func (o *VersionStats) SetSamples(v float64)`

SetSamples sets Samples field to given value.


### GetFields

`func (o *VersionStats) GetFields() map[string]interface{}`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *VersionStats) GetFieldsOk() (*map[string]interface{}, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *VersionStats) SetFields(v map[string]interface{})`

SetFields sets Fields field to given value.


### GetGlobalKpis

`func (o *VersionStats) GetGlobalKpis() map[string]interface{}`

GetGlobalKpis returns the GlobalKpis field if non-nil, zero value otherwise.

### GetGlobalKpisOk

`func (o *VersionStats) GetGlobalKpisOk() (*map[string]interface{}, bool)`

GetGlobalKpisOk returns a tuple with the GlobalKpis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalKpis

`func (o *VersionStats) SetGlobalKpis(v map[string]interface{})`

SetGlobalKpis sets GlobalKpis field to given value.

### HasGlobalKpis

`func (o *VersionStats) HasGlobalKpis() bool`

HasGlobalKpis returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


