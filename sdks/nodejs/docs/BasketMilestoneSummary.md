# TebexHeadlessApi.BasketMilestoneSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**programId** | **Number** |  | 
**pointTerm** | **String** |  | 
**pointBalance** | **Number** |  | 
**currentMilestoneId** | **Number** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. | 
**nextMilestoneId** | **Number** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. | 
**pointsToNextMilestone** | **Number** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. | 


