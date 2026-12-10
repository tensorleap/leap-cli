# ComparedSplit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | [**VersionStats**](VersionStats.md) |  | 
**Candidate** | [**VersionStats**](VersionStats.md) |  | 
**State** | **string** |  | 

## Methods

### NewComparedSplit

`func NewComparedSplit(reference VersionStats, candidate VersionStats, state string, ) *ComparedSplit`

NewComparedSplit instantiates a new ComparedSplit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComparedSplitWithDefaults

`func NewComparedSplitWithDefaults() *ComparedSplit`

NewComparedSplitWithDefaults instantiates a new ComparedSplit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *ComparedSplit) GetReference() VersionStats`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *ComparedSplit) GetReferenceOk() (*VersionStats, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *ComparedSplit) SetReference(v VersionStats)`

SetReference sets Reference field to given value.


### GetCandidate

`func (o *ComparedSplit) GetCandidate() VersionStats`

GetCandidate returns the Candidate field if non-nil, zero value otherwise.

### GetCandidateOk

`func (o *ComparedSplit) GetCandidateOk() (*VersionStats, bool)`

GetCandidateOk returns a tuple with the Candidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidate

`func (o *ComparedSplit) SetCandidate(v VersionStats)`

SetCandidate sets Candidate field to given value.


### GetState

`func (o *ComparedSplit) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ComparedSplit) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ComparedSplit) SetState(v string)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


