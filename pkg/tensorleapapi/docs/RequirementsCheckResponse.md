# RequirementsCheckResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckId** | Pointer to **string** |  | [optional] 
**State** | [**RequirementsCheckState**](RequirementsCheckState.md) |  | 
**Result** | Pointer to [**PythonPackagesResult**](PythonPackagesResult.md) |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 

## Methods

### NewRequirementsCheckResponse

`func NewRequirementsCheckResponse(state RequirementsCheckState, ) *RequirementsCheckResponse`

NewRequirementsCheckResponse instantiates a new RequirementsCheckResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequirementsCheckResponseWithDefaults

`func NewRequirementsCheckResponseWithDefaults() *RequirementsCheckResponse`

NewRequirementsCheckResponseWithDefaults instantiates a new RequirementsCheckResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckId

`func (o *RequirementsCheckResponse) GetCheckId() string`

GetCheckId returns the CheckId field if non-nil, zero value otherwise.

### GetCheckIdOk

`func (o *RequirementsCheckResponse) GetCheckIdOk() (*string, bool)`

GetCheckIdOk returns a tuple with the CheckId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckId

`func (o *RequirementsCheckResponse) SetCheckId(v string)`

SetCheckId sets CheckId field to given value.

### HasCheckId

`func (o *RequirementsCheckResponse) HasCheckId() bool`

HasCheckId returns a boolean if a field has been set.

### GetState

`func (o *RequirementsCheckResponse) GetState() RequirementsCheckState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *RequirementsCheckResponse) GetStateOk() (*RequirementsCheckState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *RequirementsCheckResponse) SetState(v RequirementsCheckState)`

SetState sets State field to given value.


### GetResult

`func (o *RequirementsCheckResponse) GetResult() PythonPackagesResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *RequirementsCheckResponse) GetResultOk() (*PythonPackagesResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *RequirementsCheckResponse) SetResult(v PythonPackagesResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *RequirementsCheckResponse) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetMessage

`func (o *RequirementsCheckResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *RequirementsCheckResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *RequirementsCheckResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *RequirementsCheckResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


