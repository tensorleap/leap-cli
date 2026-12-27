# GroupCounts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Flagged** | [**ProgressCounts**](ProgressCounts.md) |  | 
**NotFlagged** | [**ProgressCounts**](ProgressCounts.md) |  | 

## Methods

### NewGroupCounts

`func NewGroupCounts(flagged ProgressCounts, notFlagged ProgressCounts, ) *GroupCounts`

NewGroupCounts instantiates a new GroupCounts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupCountsWithDefaults

`func NewGroupCountsWithDefaults() *GroupCounts`

NewGroupCountsWithDefaults instantiates a new GroupCounts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFlagged

`func (o *GroupCounts) GetFlagged() ProgressCounts`

GetFlagged returns the Flagged field if non-nil, zero value otherwise.

### GetFlaggedOk

`func (o *GroupCounts) GetFlaggedOk() (*ProgressCounts, bool)`

GetFlaggedOk returns a tuple with the Flagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagged

`func (o *GroupCounts) SetFlagged(v ProgressCounts)`

SetFlagged sets Flagged field to given value.


### GetNotFlagged

`func (o *GroupCounts) GetNotFlagged() ProgressCounts`

GetNotFlagged returns the NotFlagged field if non-nil, zero value otherwise.

### GetNotFlaggedOk

`func (o *GroupCounts) GetNotFlaggedOk() (*ProgressCounts, bool)`

GetNotFlaggedOk returns a tuple with the NotFlagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotFlagged

`func (o *GroupCounts) SetNotFlagged(v ProgressCounts)`

SetNotFlagged sets NotFlagged field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


