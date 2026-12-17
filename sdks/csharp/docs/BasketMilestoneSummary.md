# TebexHeadless.Model.BasketMilestoneSummary
A short summary of the basket player's Milestones progress. Only returned by `getBasket`, and only when the basket has an authenticated player and the store has an active program. Use `getMilestoneProgress` for the full detail.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProgramId** | **int** |  | 
**PointTerm** | **string** |  | 
**PointBalance** | **int** |  | 
**CurrentMilestoneId** | **int?** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. | 
**NextMilestoneId** | **int?** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. | 
**PointsToNextMilestone** | **int?** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

