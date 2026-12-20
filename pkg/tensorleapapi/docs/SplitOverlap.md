# SplitOverlap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | **string** |  | 
**Reference** | **float64** |  | 
**Candidate** | **float64** |  | 
**Shared** | **float64** | Sample ids both versions have; exact up to 40,000 per split, within about 1% above. | 

## Methods

### NewSplitOverlap

`func NewSplitOverlap(state string, reference float64, candidate float64, shared float64, ) *SplitOverlap`

NewSplitOverlap instantiates a new SplitOverlap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplitOverlapWithDefaults

`func NewSplitOverlapWithDefaults() *SplitOverlap`

NewSplitOverlapWithDefaults instantiates a new SplitOverlap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *SplitOverlap) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SplitOverlap) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SplitOverlap) SetState(v string)`

SetState sets State field to given value.


### GetReference

`func (o *SplitOverlap) GetReference() float64`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *SplitOverlap) GetReferenceOk() (*float64, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *SplitOverlap) SetReference(v float64)`

SetReference sets Reference field to given value.


### GetCandidate

`func (o *SplitOverlap) GetCandidate() float64`

GetCandidate returns the Candidate field if non-nil, zero value otherwise.

### GetCandidateOk

`func (o *SplitOverlap) GetCandidateOk() (*float64, bool)`

GetCandidateOk returns a tuple with the Candidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidate

`func (o *SplitOverlap) SetCandidate(v float64)`

SetCandidate sets Candidate field to given value.


### GetShared

`func (o *SplitOverlap) GetShared() float64`

GetShared returns the Shared field if non-nil, zero value otherwise.

### GetSharedOk

`func (o *SplitOverlap) GetSharedOk() (*float64, bool)`

GetSharedOk returns a tuple with the Shared field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShared

`func (o *SplitOverlap) SetShared(v float64)`

SetShared sets Shared field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


