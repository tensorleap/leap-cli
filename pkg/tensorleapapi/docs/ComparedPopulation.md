# ComparedPopulation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | [**VersionStats**](VersionStats.md) |  | 
**Candidate** | [**VersionStats**](VersionStats.md) |  | 
**Id** | **string** |  | 

## Methods

### NewComparedPopulation

`func NewComparedPopulation(reference VersionStats, candidate VersionStats, id string, ) *ComparedPopulation`

NewComparedPopulation instantiates a new ComparedPopulation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComparedPopulationWithDefaults

`func NewComparedPopulationWithDefaults() *ComparedPopulation`

NewComparedPopulationWithDefaults instantiates a new ComparedPopulation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *ComparedPopulation) GetReference() VersionStats`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *ComparedPopulation) GetReferenceOk() (*VersionStats, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *ComparedPopulation) SetReference(v VersionStats)`

SetReference sets Reference field to given value.


### GetCandidate

`func (o *ComparedPopulation) GetCandidate() VersionStats`

GetCandidate returns the Candidate field if non-nil, zero value otherwise.

### GetCandidateOk

`func (o *ComparedPopulation) GetCandidateOk() (*VersionStats, bool)`

GetCandidateOk returns a tuple with the Candidate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidate

`func (o *ComparedPopulation) SetCandidate(v VersionStats)`

SetCandidate sets Candidate field to given value.


### GetId

`func (o *ComparedPopulation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ComparedPopulation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ComparedPopulation) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


