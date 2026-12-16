# ComparedGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | [**VersionStats**](VersionStats.md) |  | 
**Candidate** | [**VersionStats**](VersionStats.md) |  | 

## Methods

### NewComparedGroup

`func NewComparedGroup(reference VersionStats, candidate VersionStats, ) *ComparedGroup`

NewComparedGroup instantiates a new ComparedGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComparedGroupWithDefaults

`func NewComparedGroupWithDefaults() *ComparedGroup`

NewComparedGroupWithDefaults instantiates a new ComparedGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *ComparedGroup) GetReference() VersionStats`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *ComparedGroup) GetReferenceOk() (*VersionStats, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *ComparedGroup) SetReference(v VersionStats)`

SetReference sets Reference field to given value.


### GetCandidate

`func (o *ComparedGroup) GetCandidate() VersionStats`

GetCandidate returns the Candidate field if non-nil, zero value otherwise.

### GetCandidateOk

`func (o *ComparedGroup) GetCandidateOk() (*VersionStats, bool)`

GetCandidateOk returns a tuple with the Candidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidate

`func (o *ComparedGroup) SetCandidate(v VersionStats)`

SetCandidate sets Candidate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


