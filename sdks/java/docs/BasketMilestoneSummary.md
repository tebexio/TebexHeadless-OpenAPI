

# BasketMilestoneSummary

A short summary of the basket player's Milestones progress. Only returned by `getBasket`, and only when the basket has an authenticated player and the store has an active program. Use `getMilestoneProgress` for the full detail.

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**programId** | **Integer** |  |  |
|**pointTerm** | **String** |  |  |
|**pointBalance** | **Integer** |  |  |
|**currentMilestoneId** | **Integer** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. |  |
|**nextMilestoneId** | **Integer** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. |  |
|**pointsToNextMilestone** | **Integer** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. |  |



