# MilestoneProgress

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Program** | [**MilestoneProgram**](MilestoneProgram.md) |  | 
**UsernameId** | **string** | The platform ID of the basket&#39;s authenticated player. | 
**CurrentMilestone** | [**NullableMilestone**](Milestone.md) |  | 
**NextMilestone** | [**NullableMilestone**](Milestone.md) |  | 
**PointBalance** | **int32** | Points earned in the current period. | 
**PointsToNextMilestone** | **NullableInt32** | Points still needed to reach &#x60;next_milestone&#x60;. Null when &#x60;next_milestone&#x60; is null. | 
**AvailableRewards** | [**[]MilestoneReward**](MilestoneReward.md) | Rewards on reached milestones that the player can still use this period. | 
**ClaimedRewards** | [**[]MilestoneReward**](MilestoneReward.md) | Rewards already used this period. An &#x60;exclusive&#x60; reward counts once bought, or while held in this basket. A &#x60;free&#x60; or &#x60;discount&#x60; reward counts once its purchase is complete. | 
**LockedRewards** | [**[]MilestoneReward**](MilestoneReward.md) | Rewards on milestones the player has not reached. | 
**MilestoneReachedAt** | **NullableTime** | When the player reached &#x60;current_milestone&#x60; this period. Null when &#x60;current_milestone&#x60; is null, and for a player with no purchases yet this period (even if they hold a 0-point milestone). | 

## Methods

### NewMilestoneProgress

`func NewMilestoneProgress(program MilestoneProgram, usernameId string, currentMilestone NullableMilestone, nextMilestone NullableMilestone, pointBalance int32, pointsToNextMilestone NullableInt32, availableRewards []MilestoneReward, claimedRewards []MilestoneReward, lockedRewards []MilestoneReward, milestoneReachedAt NullableTime, ) *MilestoneProgress`

NewMilestoneProgress instantiates a new MilestoneProgress object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestoneProgressWithDefaults

`func NewMilestoneProgressWithDefaults() *MilestoneProgress`

NewMilestoneProgressWithDefaults instantiates a new MilestoneProgress object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProgram

`func (o *MilestoneProgress) GetProgram() MilestoneProgram`

GetProgram returns the Program field if non-nil, zero value otherwise.

### GetProgramOk

`func (o *MilestoneProgress) GetProgramOk() (*MilestoneProgram, bool)`

GetProgramOk returns a tuple with the Program field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgram

`func (o *MilestoneProgress) SetProgram(v MilestoneProgram)`

SetProgram sets Program field to given value.


### GetUsernameId

`func (o *MilestoneProgress) GetUsernameId() string`

GetUsernameId returns the UsernameId field if non-nil, zero value otherwise.

### GetUsernameIdOk

`func (o *MilestoneProgress) GetUsernameIdOk() (*string, bool)`

GetUsernameIdOk returns a tuple with the UsernameId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameId

`func (o *MilestoneProgress) SetUsernameId(v string)`

SetUsernameId sets UsernameId field to given value.


### GetCurrentMilestone

`func (o *MilestoneProgress) GetCurrentMilestone() Milestone`

GetCurrentMilestone returns the CurrentMilestone field if non-nil, zero value otherwise.

### GetCurrentMilestoneOk

`func (o *MilestoneProgress) GetCurrentMilestoneOk() (*Milestone, bool)`

GetCurrentMilestoneOk returns a tuple with the CurrentMilestone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentMilestone

`func (o *MilestoneProgress) SetCurrentMilestone(v Milestone)`

SetCurrentMilestone sets CurrentMilestone field to given value.


### SetCurrentMilestoneNil

`func (o *MilestoneProgress) SetCurrentMilestoneNil(b bool)`

 SetCurrentMilestoneNil sets the value for CurrentMilestone to be an explicit nil

### UnsetCurrentMilestone
`func (o *MilestoneProgress) UnsetCurrentMilestone()`

UnsetCurrentMilestone ensures that no value is present for CurrentMilestone, not even an explicit nil
### GetNextMilestone

`func (o *MilestoneProgress) GetNextMilestone() Milestone`

GetNextMilestone returns the NextMilestone field if non-nil, zero value otherwise.

### GetNextMilestoneOk

`func (o *MilestoneProgress) GetNextMilestoneOk() (*Milestone, bool)`

GetNextMilestoneOk returns a tuple with the NextMilestone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextMilestone

`func (o *MilestoneProgress) SetNextMilestone(v Milestone)`

SetNextMilestone sets NextMilestone field to given value.


### SetNextMilestoneNil

`func (o *MilestoneProgress) SetNextMilestoneNil(b bool)`

 SetNextMilestoneNil sets the value for NextMilestone to be an explicit nil

### UnsetNextMilestone
`func (o *MilestoneProgress) UnsetNextMilestone()`

UnsetNextMilestone ensures that no value is present for NextMilestone, not even an explicit nil
### GetPointBalance

`func (o *MilestoneProgress) GetPointBalance() int32`

GetPointBalance returns the PointBalance field if non-nil, zero value otherwise.

### GetPointBalanceOk

`func (o *MilestoneProgress) GetPointBalanceOk() (*int32, bool)`

GetPointBalanceOk returns a tuple with the PointBalance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointBalance

`func (o *MilestoneProgress) SetPointBalance(v int32)`

SetPointBalance sets PointBalance field to given value.


### GetPointsToNextMilestone

`func (o *MilestoneProgress) GetPointsToNextMilestone() int32`

GetPointsToNextMilestone returns the PointsToNextMilestone field if non-nil, zero value otherwise.

### GetPointsToNextMilestoneOk

`func (o *MilestoneProgress) GetPointsToNextMilestoneOk() (*int32, bool)`

GetPointsToNextMilestoneOk returns a tuple with the PointsToNextMilestone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointsToNextMilestone

`func (o *MilestoneProgress) SetPointsToNextMilestone(v int32)`

SetPointsToNextMilestone sets PointsToNextMilestone field to given value.


### SetPointsToNextMilestoneNil

`func (o *MilestoneProgress) SetPointsToNextMilestoneNil(b bool)`

 SetPointsToNextMilestoneNil sets the value for PointsToNextMilestone to be an explicit nil

### UnsetPointsToNextMilestone
`func (o *MilestoneProgress) UnsetPointsToNextMilestone()`

UnsetPointsToNextMilestone ensures that no value is present for PointsToNextMilestone, not even an explicit nil
### GetAvailableRewards

`func (o *MilestoneProgress) GetAvailableRewards() []MilestoneReward`

GetAvailableRewards returns the AvailableRewards field if non-nil, zero value otherwise.

### GetAvailableRewardsOk

`func (o *MilestoneProgress) GetAvailableRewardsOk() (*[]MilestoneReward, bool)`

GetAvailableRewardsOk returns a tuple with the AvailableRewards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableRewards

`func (o *MilestoneProgress) SetAvailableRewards(v []MilestoneReward)`

SetAvailableRewards sets AvailableRewards field to given value.


### GetClaimedRewards

`func (o *MilestoneProgress) GetClaimedRewards() []MilestoneReward`

GetClaimedRewards returns the ClaimedRewards field if non-nil, zero value otherwise.

### GetClaimedRewardsOk

`func (o *MilestoneProgress) GetClaimedRewardsOk() (*[]MilestoneReward, bool)`

GetClaimedRewardsOk returns a tuple with the ClaimedRewards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedRewards

`func (o *MilestoneProgress) SetClaimedRewards(v []MilestoneReward)`

SetClaimedRewards sets ClaimedRewards field to given value.


### GetLockedRewards

`func (o *MilestoneProgress) GetLockedRewards() []MilestoneReward`

GetLockedRewards returns the LockedRewards field if non-nil, zero value otherwise.

### GetLockedRewardsOk

`func (o *MilestoneProgress) GetLockedRewardsOk() (*[]MilestoneReward, bool)`

GetLockedRewardsOk returns a tuple with the LockedRewards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLockedRewards

`func (o *MilestoneProgress) SetLockedRewards(v []MilestoneReward)`

SetLockedRewards sets LockedRewards field to given value.


### GetMilestoneReachedAt

`func (o *MilestoneProgress) GetMilestoneReachedAt() time.Time`

GetMilestoneReachedAt returns the MilestoneReachedAt field if non-nil, zero value otherwise.

### GetMilestoneReachedAtOk

`func (o *MilestoneProgress) GetMilestoneReachedAtOk() (*time.Time, bool)`

GetMilestoneReachedAtOk returns a tuple with the MilestoneReachedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestoneReachedAt

`func (o *MilestoneProgress) SetMilestoneReachedAt(v time.Time)`

SetMilestoneReachedAt sets MilestoneReachedAt field to given value.


### SetMilestoneReachedAtNil

`func (o *MilestoneProgress) SetMilestoneReachedAtNil(b bool)`

 SetMilestoneReachedAtNil sets the value for MilestoneReachedAt to be an explicit nil

### UnsetMilestoneReachedAt
`func (o *MilestoneProgress) UnsetMilestoneReachedAt()`

UnsetMilestoneReachedAt ensures that no value is present for MilestoneReachedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


