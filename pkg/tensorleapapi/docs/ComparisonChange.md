# ComparisonChange

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | Pointer to **float64** |  | [optional] 
**Candidate** | Pointer to **float64** |  | [optional] 
**Delta** | Pointer to **float64** |  | [optional] 
**Margin** | Pointer to **float64** |  | [optional] 
**Samples** | **float64** |  | 
**Better** | Pointer to **bool** |  | [optional] 
**TooFew** | **bool** |  | 

## Methods

### NewComparisonChange

`func NewComparisonChange(samples float64, tooFew bool, ) *ComparisonChange`

NewComparisonChange instantiates a new ComparisonChange object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComparisonChangeWithDefaults

`func NewComparisonChangeWithDefaults() *ComparisonChange`

NewComparisonChangeWithDefaults instantiates a new ComparisonChange object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *ComparisonChange) GetReference() float64`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *ComparisonChange) GetReferenceOk() (*float64, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *ComparisonChange) SetReference(v float64)`

SetReference sets Reference field to given value.

### HasReference

`func (o *ComparisonChange) HasReference() bool`

HasReference returns a boolean if a field has been set.

### GetCandidate

`func (o *ComparisonChange) GetCandidate() float64`

GetCandidate returns the Candidate field if non-nil, zero value otherwise.

### GetCandidateOk

`func (o *ComparisonChange) GetCandidateOk() (*float64, bool)`

GetCandidateOk returns a tuple with the Candidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidate

`func (o *ComparisonChange) SetCandidate(v float64)`

SetCandidate sets Candidate field to given value.

### HasCandidate

`func (o *ComparisonChange) HasCandidate() bool`

HasCandidate returns a boolean if a field has been set.

### GetDelta

`func (o *ComparisonChange) GetDelta() float64`

GetDelta returns the Delta field if non-nil, zero value otherwise.

### GetDeltaOk

`func (o *ComparisonChange) GetDeltaOk() (*float64, bool)`

GetDeltaOk returns a tuple with the Delta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelta

`func (o *ComparisonChange) SetDelta(v float64)`

SetDelta sets Delta field to given value.

### HasDelta

`func (o *ComparisonChange) HasDelta() bool`

HasDelta returns a boolean if a field has been set.

### GetMargin

`func (o *ComparisonChange) GetMargin() float64`

GetMargin returns the Margin field if non-nil, zero value otherwise.

### GetMarginOk

`func (o *ComparisonChange) GetMarginOk() (*float64, bool)`

GetMarginOk returns a tuple with the Margin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMargin

`func (o *ComparisonChange) SetMargin(v float64)`

SetMargin sets Margin field to given value.

### HasMargin

`func (o *ComparisonChange) HasMargin() bool`

HasMargin returns a boolean if a field has been set.

### GetSamples

`func (o *ComparisonChange) GetSamples() float64`

GetSamples returns the Samples field if non-nil, zero value otherwise.

### GetSamplesOk

`func (o *ComparisonChange) GetSamplesOk() (*float64, bool)`

GetSamplesOk returns a tuple with the Samples field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSamples

`func (o *ComparisonChange) SetSamples(v float64)`

SetSamples sets Samples field to given value.


### GetBetter

`func (o *ComparisonChange) GetBetter() bool`

GetBetter returns the Better field if non-nil, zero value otherwise.

### GetBetterOk

`func (o *ComparisonChange) GetBetterOk() (*bool, bool)`

GetBetterOk returns a tuple with the Better field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBetter

`func (o *ComparisonChange) SetBetter(v bool)`

SetBetter sets Better field to given value.

### HasBetter

`func (o *ComparisonChange) HasBetter() bool`

HasBetter returns a boolean if a field has been set.

### GetTooFew

`func (o *ComparisonChange) GetTooFew() bool`

GetTooFew returns the TooFew field if non-nil, zero value otherwise.

### GetTooFewOk

`func (o *ComparisonChange) GetTooFewOk() (*bool, bool)`

GetTooFewOk returns a tuple with the TooFew field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTooFew

`func (o *ComparisonChange) SetTooFew(v bool)`

SetTooFew sets TooFew field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


