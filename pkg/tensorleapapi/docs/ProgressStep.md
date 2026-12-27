# ProgressStep

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReferenceVersionId** | **string** |  | 
**ComputedAt** | Pointer to **time.Time** |  | [optional] 
**Overlap** | Pointer to [**ComparisonOverlap**](ComparisonOverlap.md) |  | [optional] 
**Overall** | [**[]OverallRow**](OverallRow.md) |  | 
**Verdict** | Pointer to [**ComparisonVerb**](ComparisonVerb.md) |  | [optional] 
**SettingsDiffer** | **bool** |  | 
**FailureModesOmitted** | Pointer to [**OmittedFailureModes**](OmittedFailureModes.md) |  | [optional] 

## Methods

### NewProgressStep

`func NewProgressStep(referenceVersionId string, overall []OverallRow, settingsDiffer bool, ) *ProgressStep`

NewProgressStep instantiates a new ProgressStep object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressStepWithDefaults

`func NewProgressStepWithDefaults() *ProgressStep`

NewProgressStepWithDefaults instantiates a new ProgressStep object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReferenceVersionId

`func (o *ProgressStep) GetReferenceVersionId() string`

GetReferenceVersionId returns the ReferenceVersionId field if non-nil, zero value otherwise.

### GetReferenceVersionIdOk

`func (o *ProgressStep) GetReferenceVersionIdOk() (*string, bool)`

GetReferenceVersionIdOk returns a tuple with the ReferenceVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceVersionId

`func (o *ProgressStep) SetReferenceVersionId(v string)`

SetReferenceVersionId sets ReferenceVersionId field to given value.


### GetComputedAt

`func (o *ProgressStep) GetComputedAt() time.Time`

GetComputedAt returns the ComputedAt field if non-nil, zero value otherwise.

### GetComputedAtOk

`func (o *ProgressStep) GetComputedAtOk() (*time.Time, bool)`

GetComputedAtOk returns a tuple with the ComputedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputedAt

`func (o *ProgressStep) SetComputedAt(v time.Time)`

SetComputedAt sets ComputedAt field to given value.

### HasComputedAt

`func (o *ProgressStep) HasComputedAt() bool`

HasComputedAt returns a boolean if a field has been set.

### GetOverlap

`func (o *ProgressStep) GetOverlap() ComparisonOverlap`

GetOverlap returns the Overlap field if non-nil, zero value otherwise.

### GetOverlapOk

`func (o *ProgressStep) GetOverlapOk() (*ComparisonOverlap, bool)`

GetOverlapOk returns a tuple with the Overlap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverlap

`func (o *ProgressStep) SetOverlap(v ComparisonOverlap)`

SetOverlap sets Overlap field to given value.

### HasOverlap

`func (o *ProgressStep) HasOverlap() bool`

HasOverlap returns a boolean if a field has been set.

### GetOverall

`func (o *ProgressStep) GetOverall() []OverallRow`

GetOverall returns the Overall field if non-nil, zero value otherwise.

### GetOverallOk

`func (o *ProgressStep) GetOverallOk() (*[]OverallRow, bool)`

GetOverallOk returns a tuple with the Overall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverall

`func (o *ProgressStep) SetOverall(v []OverallRow)`

SetOverall sets Overall field to given value.


### GetVerdict

`func (o *ProgressStep) GetVerdict() ComparisonVerb`

GetVerdict returns the Verdict field if non-nil, zero value otherwise.

### GetVerdictOk

`func (o *ProgressStep) GetVerdictOk() (*ComparisonVerb, bool)`

GetVerdictOk returns a tuple with the Verdict field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerdict

`func (o *ProgressStep) SetVerdict(v ComparisonVerb)`

SetVerdict sets Verdict field to given value.

### HasVerdict

`func (o *ProgressStep) HasVerdict() bool`

HasVerdict returns a boolean if a field has been set.

### GetSettingsDiffer

`func (o *ProgressStep) GetSettingsDiffer() bool`

GetSettingsDiffer returns the SettingsDiffer field if non-nil, zero value otherwise.

### GetSettingsDifferOk

`func (o *ProgressStep) GetSettingsDifferOk() (*bool, bool)`

GetSettingsDifferOk returns a tuple with the SettingsDiffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettingsDiffer

`func (o *ProgressStep) SetSettingsDiffer(v bool)`

SetSettingsDiffer sets SettingsDiffer field to given value.


### GetFailureModesOmitted

`func (o *ProgressStep) GetFailureModesOmitted() OmittedFailureModes`

GetFailureModesOmitted returns the FailureModesOmitted field if non-nil, zero value otherwise.

### GetFailureModesOmittedOk

`func (o *ProgressStep) GetFailureModesOmittedOk() (*OmittedFailureModes, bool)`

GetFailureModesOmittedOk returns a tuple with the FailureModesOmitted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureModesOmitted

`func (o *ProgressStep) SetFailureModesOmitted(v OmittedFailureModes)`

SetFailureModesOmitted sets FailureModesOmitted field to given value.

### HasFailureModesOmitted

`func (o *ProgressStep) HasFailureModesOmitted() bool`

HasFailureModesOmitted returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


