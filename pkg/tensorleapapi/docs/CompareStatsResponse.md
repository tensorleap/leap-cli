# CompareStatsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Overlap** | [**[]SplitOverlap**](SplitOverlap.md) |  | 
**Overall** | [**ComparedGroup**](ComparedGroup.md) |  | 
**Splits** | [**[]ComparedSplit**](ComparedSplit.md) |  | 
**Populations** | [**[]ComparedPopulation**](ComparedPopulation.md) |  | 
**MissingPopulations** | **[]string** | Populations whose filter could not be built (e.g. a deleted cluster blob). | 

## Methods

### NewCompareStatsResponse

`func NewCompareStatsResponse(overlap []SplitOverlap, overall ComparedGroup, splits []ComparedSplit, populations []ComparedPopulation, missingPopulations []string, ) *CompareStatsResponse`

NewCompareStatsResponse instantiates a new CompareStatsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompareStatsResponseWithDefaults

`func NewCompareStatsResponseWithDefaults() *CompareStatsResponse`

NewCompareStatsResponseWithDefaults instantiates a new CompareStatsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOverlap

`func (o *CompareStatsResponse) GetOverlap() []SplitOverlap`

GetOverlap returns the Overlap field if non-nil, zero value otherwise.

### GetOverlapOk

`func (o *CompareStatsResponse) GetOverlapOk() (*[]SplitOverlap, bool)`

GetOverlapOk returns a tuple with the Overlap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverlap

`func (o *CompareStatsResponse) SetOverlap(v []SplitOverlap)`

SetOverlap sets Overlap field to given value.


### GetOverall

`func (o *CompareStatsResponse) GetOverall() ComparedGroup`

GetOverall returns the Overall field if non-nil, zero value otherwise.

### GetOverallOk

`func (o *CompareStatsResponse) GetOverallOk() (*ComparedGroup, bool)`

GetOverallOk returns a tuple with the Overall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverall

`func (o *CompareStatsResponse) SetOverall(v ComparedGroup)`

SetOverall sets Overall field to given value.


### GetSplits

`func (o *CompareStatsResponse) GetSplits() []ComparedSplit`

GetSplits returns the Splits field if non-nil, zero value otherwise.

### GetSplitsOk

`func (o *CompareStatsResponse) GetSplitsOk() (*[]ComparedSplit, bool)`

GetSplitsOk returns a tuple with the Splits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplits

`func (o *CompareStatsResponse) SetSplits(v []ComparedSplit)`

SetSplits sets Splits field to given value.


### GetPopulations

`func (o *CompareStatsResponse) GetPopulations() []ComparedPopulation`

GetPopulations returns the Populations field if non-nil, zero value otherwise.

### GetPopulationsOk

`func (o *CompareStatsResponse) GetPopulationsOk() (*[]ComparedPopulation, bool)`

GetPopulationsOk returns a tuple with the Populations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPopulations

`func (o *CompareStatsResponse) SetPopulations(v []ComparedPopulation)`

SetPopulations sets Populations field to given value.


### GetMissingPopulations

`func (o *CompareStatsResponse) GetMissingPopulations() []string`

GetMissingPopulations returns the MissingPopulations field if non-nil, zero value otherwise.

### GetMissingPopulationsOk

`func (o *CompareStatsResponse) GetMissingPopulationsOk() (*[]string, bool)`

GetMissingPopulationsOk returns a tuple with the MissingPopulations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissingPopulations

`func (o *CompareStatsResponse) SetMissingPopulations(v []string)`

SetMissingPopulations sets MissingPopulations field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


