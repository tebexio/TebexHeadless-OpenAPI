# TebexHeadless.Model.MilestoneProgress
A player's progress in the current period of the store's Milestones program.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Program** | [**MilestoneProgram**](MilestoneProgram.md) |  | 
**UsernameId** | **string** | The platform ID of the basket&#39;s authenticated player. | 
**CurrentMilestone** | [**Milestone**](Milestone.md) |  | 
**NextMilestone** | [**Milestone**](Milestone.md) |  | 
**PointBalance** | **int** | Points earned in the current period. | 
**PointsToNextMilestone** | **int?** | Points still needed to reach &#x60;next_milestone&#x60;. Null when &#x60;next_milestone&#x60; is null. | 
**AvailableRewards** | [**List&lt;MilestoneReward&gt;**](MilestoneReward.md) | Rewards on reached milestones that the player can still use this period. | 
**ClaimedRewards** | [**List&lt;MilestoneReward&gt;**](MilestoneReward.md) | Rewards already used this period. An &#x60;exclusive&#x60; reward counts once bought, or while held in this basket. A &#x60;free&#x60; or &#x60;discount&#x60; reward counts once its purchase is complete. | 
**LockedRewards** | [**List&lt;MilestoneReward&gt;**](MilestoneReward.md) | Rewards on milestones the player has not reached. | 
**MilestoneReachedAt** | **DateTime?** | When the player reached &#x60;current_milestone&#x60; this period. Null when &#x60;current_milestone&#x60; is null, and for a player with no purchases yet this period (even if they hold a 0-point milestone). | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

