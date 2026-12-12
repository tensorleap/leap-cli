# PythonPackagesStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FolderEnabled** | **bool** |  | 
**Folder** | **string** |  | 
**FolderState** | [**PythonPackagesFolderState**](PythonPackagesFolderState.md) |  | 
**WheelCount** | **float64** |  | 
**PipServerEnabled** | **bool** |  | 
**PipServerUrls** | **[]string** |  | 
**IsAirgap** | **bool** |  | 
**NothingSet** | **bool** |  | 
**PythonVersion** | **string** |  | 
**Platform** | **string** |  | 
**Collisions** | [**[]PythonPackagesCollision**](PythonPackagesCollision.md) |  | 
**PipServerProblem** | Pointer to [**PythonPackagesResult**](PythonPackagesResult.md) |  | [optional] 
**Messages** | **[]string** |  | 

## Methods

### NewPythonPackagesStatus

`func NewPythonPackagesStatus(folderEnabled bool, folder string, folderState PythonPackagesFolderState, wheelCount float64, pipServerEnabled bool, pipServerUrls []string, isAirgap bool, nothingSet bool, pythonVersion string, platform string, collisions []PythonPackagesCollision, messages []string, ) *PythonPackagesStatus`

NewPythonPackagesStatus instantiates a new PythonPackagesStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPythonPackagesStatusWithDefaults

`func NewPythonPackagesStatusWithDefaults() *PythonPackagesStatus`

NewPythonPackagesStatusWithDefaults instantiates a new PythonPackagesStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFolderEnabled

`func (o *PythonPackagesStatus) GetFolderEnabled() bool`

GetFolderEnabled returns the FolderEnabled field if non-nil, zero value otherwise.

### GetFolderEnabledOk

`func (o *PythonPackagesStatus) GetFolderEnabledOk() (*bool, bool)`

GetFolderEnabledOk returns a tuple with the FolderEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolderEnabled

`func (o *PythonPackagesStatus) SetFolderEnabled(v bool)`

SetFolderEnabled sets FolderEnabled field to given value.


### GetFolder

`func (o *PythonPackagesStatus) GetFolder() string`

GetFolder returns the Folder field if non-nil, zero value otherwise.

### GetFolderOk

`func (o *PythonPackagesStatus) GetFolderOk() (*string, bool)`

GetFolderOk returns a tuple with the Folder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolder

`func (o *PythonPackagesStatus) SetFolder(v string)`

SetFolder sets Folder field to given value.


### GetFolderState

`func (o *PythonPackagesStatus) GetFolderState() PythonPackagesFolderState`

GetFolderState returns the FolderState field if non-nil, zero value otherwise.

### GetFolderStateOk

`func (o *PythonPackagesStatus) GetFolderStateOk() (*PythonPackagesFolderState, bool)`

GetFolderStateOk returns a tuple with the FolderState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolderState

`func (o *PythonPackagesStatus) SetFolderState(v PythonPackagesFolderState)`

SetFolderState sets FolderState field to given value.


### GetWheelCount

`func (o *PythonPackagesStatus) GetWheelCount() float64`

GetWheelCount returns the WheelCount field if non-nil, zero value otherwise.

### GetWheelCountOk

`func (o *PythonPackagesStatus) GetWheelCountOk() (*float64, bool)`

GetWheelCountOk returns a tuple with the WheelCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWheelCount

`func (o *PythonPackagesStatus) SetWheelCount(v float64)`

SetWheelCount sets WheelCount field to given value.


### GetPipServerEnabled

`func (o *PythonPackagesStatus) GetPipServerEnabled() bool`

GetPipServerEnabled returns the PipServerEnabled field if non-nil, zero value otherwise.

### GetPipServerEnabledOk

`func (o *PythonPackagesStatus) GetPipServerEnabledOk() (*bool, bool)`

GetPipServerEnabledOk returns a tuple with the PipServerEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipServerEnabled

`func (o *PythonPackagesStatus) SetPipServerEnabled(v bool)`

SetPipServerEnabled sets PipServerEnabled field to given value.


### GetPipServerUrls

`func (o *PythonPackagesStatus) GetPipServerUrls() []string`

GetPipServerUrls returns the PipServerUrls field if non-nil, zero value otherwise.

### GetPipServerUrlsOk

`func (o *PythonPackagesStatus) GetPipServerUrlsOk() (*[]string, bool)`

GetPipServerUrlsOk returns a tuple with the PipServerUrls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipServerUrls

`func (o *PythonPackagesStatus) SetPipServerUrls(v []string)`

SetPipServerUrls sets PipServerUrls field to given value.


### GetIsAirgap

`func (o *PythonPackagesStatus) GetIsAirgap() bool`

GetIsAirgap returns the IsAirgap field if non-nil, zero value otherwise.

### GetIsAirgapOk

`func (o *PythonPackagesStatus) GetIsAirgapOk() (*bool, bool)`

GetIsAirgapOk returns a tuple with the IsAirgap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAirgap

`func (o *PythonPackagesStatus) SetIsAirgap(v bool)`

SetIsAirgap sets IsAirgap field to given value.


### GetNothingSet

`func (o *PythonPackagesStatus) GetNothingSet() bool`

GetNothingSet returns the NothingSet field if non-nil, zero value otherwise.

### GetNothingSetOk

`func (o *PythonPackagesStatus) GetNothingSetOk() (*bool, bool)`

GetNothingSetOk returns a tuple with the NothingSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNothingSet

`func (o *PythonPackagesStatus) SetNothingSet(v bool)`

SetNothingSet sets NothingSet field to given value.


### GetPythonVersion

`func (o *PythonPackagesStatus) GetPythonVersion() string`

GetPythonVersion returns the PythonVersion field if non-nil, zero value otherwise.

### GetPythonVersionOk

`func (o *PythonPackagesStatus) GetPythonVersionOk() (*string, bool)`

GetPythonVersionOk returns a tuple with the PythonVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPythonVersion

`func (o *PythonPackagesStatus) SetPythonVersion(v string)`

SetPythonVersion sets PythonVersion field to given value.


### GetPlatform

`func (o *PythonPackagesStatus) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PythonPackagesStatus) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PythonPackagesStatus) SetPlatform(v string)`

SetPlatform sets Platform field to given value.


### GetCollisions

`func (o *PythonPackagesStatus) GetCollisions() []PythonPackagesCollision`

GetCollisions returns the Collisions field if non-nil, zero value otherwise.

### GetCollisionsOk

`func (o *PythonPackagesStatus) GetCollisionsOk() (*[]PythonPackagesCollision, bool)`

GetCollisionsOk returns a tuple with the Collisions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollisions

`func (o *PythonPackagesStatus) SetCollisions(v []PythonPackagesCollision)`

SetCollisions sets Collisions field to given value.


### GetPipServerProblem

`func (o *PythonPackagesStatus) GetPipServerProblem() PythonPackagesResult`

GetPipServerProblem returns the PipServerProblem field if non-nil, zero value otherwise.

### GetPipServerProblemOk

`func (o *PythonPackagesStatus) GetPipServerProblemOk() (*PythonPackagesResult, bool)`

GetPipServerProblemOk returns a tuple with the PipServerProblem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipServerProblem

`func (o *PythonPackagesStatus) SetPipServerProblem(v PythonPackagesResult)`

SetPipServerProblem sets PipServerProblem field to given value.

### HasPipServerProblem

`func (o *PythonPackagesStatus) HasPipServerProblem() bool`

HasPipServerProblem returns a boolean if a field has been set.

### GetMessages

`func (o *PythonPackagesStatus) GetMessages() []string`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *PythonPackagesStatus) GetMessagesOk() (*[]string, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *PythonPackagesStatus) SetMessages(v []string)`

SetMessages sets Messages field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


