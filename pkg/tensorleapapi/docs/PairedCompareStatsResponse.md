# PairedCompareStatsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Overall** | [**PairedGroup**](PairedGroup.md) |  | 
**Splits** | [**[]PairedSplit**](PairedSplit.md) |  | 
**Populations** | [**[]PairedPopulation**](PairedPopulation.md) |  | 
**MissingPopulations** | **[]string** | Populations whose filter could not be built (e.g. a deleted cluster blob). | 

## Methods

### NewPairedCompareStatsResponse

`func NewPairedCompareStatsResponse(overall PairedGroup, splits []PairedSplit, populations []PairedPopulation, missingPopulations []string, ) *PairedCompareStatsResponse`

NewPairedCompareStatsResponse instantiates a new PairedCompareStatsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPairedCompareStatsResponseWithDefaults

`func NewPairedCompareStatsResponseWithDefaults() *PairedCompareStatsResponse`

NewPairedCompareStatsResponseWithDefaults instantiates a new PairedCompareStatsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOverall

`func (o *PairedCompareStatsResponse) GetOverall() PairedGroup`

GetOverall returns the Overall field if non-nil, zero value otherwise.

### GetOverallOk

`func (o *PairedCompareStatsResponse) GetOverallOk() (*PairedGroup, bool)`

GetOverallOk returns a tuple with the Overall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverall

`func (o *PairedCompareStatsResponse) SetOverall(v PairedGroup)`

SetOverall sets Overall field to given value.


### GetSplits

`func (o *PairedCompareStatsResponse) GetSplits() []PairedSplit`

GetSplits returns the Splits field if non-nil, zero value otherwise.

### GetSplitsOk

`func (o *PairedCompareStatsResponse) GetSplitsOk() (*[]PairedSplit, bool)`

GetSplitsOk returns a tuple with the Splits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplits

`func (o *PairedCompareStatsResponse) SetSplits(v []PairedSplit)`

SetSplits sets Splits field to given value.


### GetPopulations

`func (o *PairedCompareStatsResponse) GetPopulations() []PairedPopulation`

GetPopulations returns the Populations field if non-nil, zero value otherwise.

### GetPopulationsOk

`func (o *PairedCompareStatsResponse) GetPopulationsOk() (*[]PairedPopulation, bool)`

GetPopulationsOk returns a tuple with the Populations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPopulations

`func (o *PairedCompareStatsResponse) SetPopulations(v []PairedPopulation)`

SetPopulations sets Populations field to given value.


### GetMissingPopulations

`func (o *PairedCompareStatsResponse) GetMissingPopulations() []string`

GetMissingPopulations returns the MissingPopulations field if non-nil, zero value otherwise.

### GetMissingPopulationsOk

`func (o *PairedCompareStatsResponse) GetMissingPopulationsOk() (*[]string, bool)`

GetMissingPopulationsOk returns a tuple with the MissingPopulations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissingPopulations

`func (o *PairedCompareStatsResponse) SetMissingPopulations(v []string)`

SetMissingPopulations sets MissingPopulations field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


