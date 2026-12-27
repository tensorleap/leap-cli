# ProgressMark

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FindingId** | **string** |  | 
**EntryId** | **string** |  | 
**State** | [**ProgressState**](ProgressState.md) |  | 
**Since** | **string** |  | 
**FixedIn** | Pointer to **string** |  | [optional] 
**Caveats** | [**[]ProgressCaveat**](ProgressCaveat.md) |  | 
**Slice** | Pointer to **string** |  | [optional] 

## Methods

### NewProgressMark

`func NewProgressMark(findingId string, entryId string, state ProgressState, since string, caveats []ProgressCaveat, ) *ProgressMark`

NewProgressMark instantiates a new ProgressMark object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProgressMarkWithDefaults

`func NewProgressMarkWithDefaults() *ProgressMark`

NewProgressMarkWithDefaults instantiates a new ProgressMark object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFindingId

`func (o *ProgressMark) GetFindingId() string`

GetFindingId returns the FindingId field if non-nil, zero value otherwise.

### GetFindingIdOk

`func (o *ProgressMark) GetFindingIdOk() (*string, bool)`

GetFindingIdOk returns a tuple with the FindingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFindingId

`func (o *ProgressMark) SetFindingId(v string)`

SetFindingId sets FindingId field to given value.


### GetEntryId

`func (o *ProgressMark) GetEntryId() string`

GetEntryId returns the EntryId field if non-nil, zero value otherwise.

### GetEntryIdOk

`func (o *ProgressMark) GetEntryIdOk() (*string, bool)`

GetEntryIdOk returns a tuple with the EntryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntryId

`func (o *ProgressMark) SetEntryId(v string)`

SetEntryId sets EntryId field to given value.


### GetState

`func (o *ProgressMark) GetState() ProgressState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ProgressMark) GetStateOk() (*ProgressState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ProgressMark) SetState(v ProgressState)`

SetState sets State field to given value.


### GetSince

`func (o *ProgressMark) GetSince() string`

GetSince returns the Since field if non-nil, zero value otherwise.

### GetSinceOk

`func (o *ProgressMark) GetSinceOk() (*string, bool)`

GetSinceOk returns a tuple with the Since field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSince

`func (o *ProgressMark) SetSince(v string)`

SetSince sets Since field to given value.


### GetFixedIn

`func (o *ProgressMark) GetFixedIn() string`

GetFixedIn returns the FixedIn field if non-nil, zero value otherwise.

### GetFixedInOk

`func (o *ProgressMark) GetFixedInOk() (*string, bool)`

GetFixedInOk returns a tuple with the FixedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedIn

`func (o *ProgressMark) SetFixedIn(v string)`

SetFixedIn sets FixedIn field to given value.

### HasFixedIn

`func (o *ProgressMark) HasFixedIn() bool`

HasFixedIn returns a boolean if a field has been set.

### GetCaveats

`func (o *ProgressMark) GetCaveats() []ProgressCaveat`

GetCaveats returns the Caveats field if non-nil, zero value otherwise.

### GetCaveatsOk

`func (o *ProgressMark) GetCaveatsOk() (*[]ProgressCaveat, bool)`

GetCaveatsOk returns a tuple with the Caveats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaveats

`func (o *ProgressMark) SetCaveats(v []ProgressCaveat)`

SetCaveats sets Caveats field to given value.


### GetSlice

`func (o *ProgressMark) GetSlice() string`

GetSlice returns the Slice field if non-nil, zero value otherwise.

### GetSliceOk

`func (o *ProgressMark) GetSliceOk() (*string, bool)`

GetSliceOk returns a tuple with the Slice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlice

`func (o *ProgressMark) SetSlice(v string)`

SetSlice sets Slice field to given value.

### HasSlice

`func (o *ProgressMark) HasSlice() bool`

HasSlice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


