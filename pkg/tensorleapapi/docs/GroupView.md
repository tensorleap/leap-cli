# GroupView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Versions** | [**[]ProgressVersion**](ProgressVersion.md) |  | 
**Oldest** | [**GroupOldest**](GroupOldest.md) |  | 
**Start** | Pointer to [**GroupStart**](GroupStart.md) |  | [optional] 
**Pending** | [**PendingSteps**](PendingSteps.md) |  | 
**Step** | Pointer to [**ProgressStep**](ProgressStep.md) |  | [optional] 
**Counts** | [**GroupCounts**](GroupCounts.md) |  | 
**Entries** | [**[]ProgressEntry**](ProgressEntry.md) |  | 

## Methods

### NewGroupView

`func NewGroupView(versions []ProgressVersion, oldest GroupOldest, pending PendingSteps, counts GroupCounts, entries []ProgressEntry, ) *GroupView`

NewGroupView instantiates a new GroupView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupViewWithDefaults

`func NewGroupViewWithDefaults() *GroupView`

NewGroupViewWithDefaults instantiates a new GroupView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersions

`func (o *GroupView) GetVersions() []ProgressVersion`

GetVersions returns the Versions field if non-nil, zero value otherwise.

### GetVersionsOk

`func (o *GroupView) GetVersionsOk() (*[]ProgressVersion, bool)`

GetVersionsOk returns a tuple with the Versions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersions

`func (o *GroupView) SetVersions(v []ProgressVersion)`

SetVersions sets Versions field to given value.


### GetOldest

`func (o *GroupView) GetOldest() GroupOldest`

GetOldest returns the Oldest field if non-nil, zero value otherwise.

### GetOldestOk

`func (o *GroupView) GetOldestOk() (*GroupOldest, bool)`

GetOldestOk returns a tuple with the Oldest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldest

`func (o *GroupView) SetOldest(v GroupOldest)`

SetOldest sets Oldest field to given value.


### GetStart

`func (o *GroupView) GetStart() GroupStart`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *GroupView) GetStartOk() (*GroupStart, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *GroupView) SetStart(v GroupStart)`

SetStart sets Start field to given value.

### HasStart

`func (o *GroupView) HasStart() bool`

HasStart returns a boolean if a field has been set.

### GetPending

`func (o *GroupView) GetPending() PendingSteps`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *GroupView) GetPendingOk() (*PendingSteps, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *GroupView) SetPending(v PendingSteps)`

SetPending sets Pending field to given value.


### GetStep

`func (o *GroupView) GetStep() ProgressStep`

GetStep returns the Step field if non-nil, zero value otherwise.

### GetStepOk

`func (o *GroupView) GetStepOk() (*ProgressStep, bool)`

GetStepOk returns a tuple with the Step field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStep

`func (o *GroupView) SetStep(v ProgressStep)`

SetStep sets Step field to given value.

### HasStep

`func (o *GroupView) HasStep() bool`

HasStep returns a boolean if a field has been set.

### GetCounts

`func (o *GroupView) GetCounts() GroupCounts`

GetCounts returns the Counts field if non-nil, zero value otherwise.

### GetCountsOk

`func (o *GroupView) GetCountsOk() (*GroupCounts, bool)`

GetCountsOk returns a tuple with the Counts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCounts

`func (o *GroupView) SetCounts(v GroupCounts)`

SetCounts sets Counts field to given value.


### GetEntries

`func (o *GroupView) GetEntries() []ProgressEntry`

GetEntries returns the Entries field if non-nil, zero value otherwise.

### GetEntriesOk

`func (o *GroupView) GetEntriesOk() (*[]ProgressEntry, bool)`

GetEntriesOk returns a tuple with the Entries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntries

`func (o *GroupView) SetEntries(v []ProgressEntry)`

SetEntries sets Entries field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


