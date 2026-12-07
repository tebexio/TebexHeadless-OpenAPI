# BasketMilestoneSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProgramId** | **int32** |  | 
**PointTerm** | **string** |  | 
**PointBalance** | **int32** |  | 
**CurrentMilestoneId** | **NullableInt32** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. | 
**NextMilestoneId** | **NullableInt32** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. | 
**PointsToNextMilestone** | **NullableInt32** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. | 

## Methods

### NewBasketMilestoneSummary

`func NewBasketMilestoneSummary(programId int32, pointTerm string, pointBalance int32, currentMilestoneId NullableInt32, nextMilestoneId NullableInt32, pointsToNextMilestone NullableInt32, ) *BasketMilestoneSummary`

NewBasketMilestoneSummary instantiates a new BasketMilestoneSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBasketMilestoneSummaryWithDefaults

`func NewBasketMilestoneSummaryWithDefaults() *BasketMilestoneSummary`

NewBasketMilestoneSummaryWithDefaults instantiates a new BasketMilestoneSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProgramId

`func (o *BasketMilestoneSummary) GetProgramId() int32`

GetProgramId returns the ProgramId field if non-nil, zero value otherwise.

### GetProgramIdOk

`func (o *BasketMilestoneSummary) GetProgramIdOk() (*int32, bool)`

GetProgramIdOk returns a tuple with the ProgramId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgramId

`func (o *BasketMilestoneSummary) SetProgramId(v int32)`

SetProgramId sets ProgramId field to given value.


### GetPointTerm

`func (o *BasketMilestoneSummary) GetPointTerm() string`

GetPointTerm returns the PointTerm field if non-nil, zero value otherwise.

### GetPointTermOk

`func (o *BasketMilestoneSummary) GetPointTermOk() (*string, bool)`

GetPointTermOk returns a tuple with the PointTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointTerm

`func (o *BasketMilestoneSummary) SetPointTerm(v string)`

SetPointTerm sets PointTerm field to given value.


### GetPointBalance

`func (o *BasketMilestoneSummary) GetPointBalance() int32`

GetPointBalance returns the PointBalance field if non-nil, zero value otherwise.

### GetPointBalanceOk

`func (o *BasketMilestoneSummary) GetPointBalanceOk() (*int32, bool)`

GetPointBalanceOk returns a tuple with the PointBalance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointBalance

`func (o *BasketMilestoneSummary) SetPointBalance(v int32)`

SetPointBalance sets PointBalance field to given value.


### GetCurrentMilestoneId

`func (o *BasketMilestoneSummary) GetCurrentMilestoneId() int32`

GetCurrentMilestoneId returns the CurrentMilestoneId field if non-nil, zero value otherwise.

### GetCurrentMilestoneIdOk

`func (o *BasketMilestoneSummary) GetCurrentMilestoneIdOk() (*int32, bool)`

GetCurrentMilestoneIdOk returns a tuple with the CurrentMilestoneId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentMilestoneId

`func (o *BasketMilestoneSummary) SetCurrentMilestoneId(v int32)`

SetCurrentMilestoneId sets CurrentMilestoneId field to given value.


### SetCurrentMilestoneIdNil

`func (o *BasketMilestoneSummary) SetCurrentMilestoneIdNil(b bool)`

 SetCurrentMilestoneIdNil sets the value for CurrentMilestoneId to be an explicit nil

### UnsetCurrentMilestoneId
`func (o *BasketMilestoneSummary) UnsetCurrentMilestoneId()`

UnsetCurrentMilestoneId ensures that no value is present for CurrentMilestoneId, not even an explicit nil
### GetNextMilestoneId

`func (o *BasketMilestoneSummary) GetNextMilestoneId() int32`

GetNextMilestoneId returns the NextMilestoneId field if non-nil, zero value otherwise.

### GetNextMilestoneIdOk

`func (o *BasketMilestoneSummary) GetNextMilestoneIdOk() (*int32, bool)`

GetNextMilestoneIdOk returns a tuple with the NextMilestoneId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextMilestoneId

`func (o *BasketMilestoneSummary) SetNextMilestoneId(v int32)`

SetNextMilestoneId sets NextMilestoneId field to given value.


### SetNextMilestoneIdNil

`func (o *BasketMilestoneSummary) SetNextMilestoneIdNil(b bool)`

 SetNextMilestoneIdNil sets the value for NextMilestoneId to be an explicit nil

### UnsetNextMilestoneId
`func (o *BasketMilestoneSummary) UnsetNextMilestoneId()`

UnsetNextMilestoneId ensures that no value is present for NextMilestoneId, not even an explicit nil
### GetPointsToNextMilestone

`func (o *BasketMilestoneSummary) GetPointsToNextMilestone() int32`

GetPointsToNextMilestone returns the PointsToNextMilestone field if non-nil, zero value otherwise.

### GetPointsToNextMilestoneOk

`func (o *BasketMilestoneSummary) GetPointsToNextMilestoneOk() (*int32, bool)`

GetPointsToNextMilestoneOk returns a tuple with the PointsToNextMilestone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointsToNextMilestone

`func (o *BasketMilestoneSummary) SetPointsToNextMilestone(v int32)`

SetPointsToNextMilestone sets PointsToNextMilestone field to given value.


### SetPointsToNextMilestoneNil

`func (o *BasketMilestoneSummary) SetPointsToNextMilestoneNil(b bool)`

 SetPointsToNextMilestoneNil sets the value for PointsToNextMilestone to be an explicit nil

### UnsetPointsToNextMilestone
`func (o *BasketMilestoneSummary) UnsetPointsToNextMilestone()`

UnsetPointsToNextMilestone ensures that no value is present for PointsToNextMilestone, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


