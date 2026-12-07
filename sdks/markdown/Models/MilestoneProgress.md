# MilestoneProgress
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **program** | [**MilestoneProgram**](MilestoneProgram.md) |  | [default to null] |
| **username\_id** | **String** | The platform ID of the basket&#39;s authenticated player. | [default to null] |
| **current\_milestone** | [**Milestone**](Milestone.md) |  | [default to null] |
| **next\_milestone** | [**Milestone**](Milestone.md) |  | [default to null] |
| **point\_balance** | **Integer** | Points earned in the current period. | [default to null] |
| **points\_to\_next\_milestone** | **Integer** | Points still needed to reach &#x60;next_milestone&#x60;. Null when &#x60;next_milestone&#x60; is null. | [default to null] |
| **available\_rewards** | [**List**](MilestoneReward.md) | Rewards on reached milestones that the player can still use this period. | [default to null] |
| **claimed\_rewards** | [**List**](MilestoneReward.md) | Rewards already used this period. An &#x60;exclusive&#x60; reward counts once bought, or while held in this basket. A &#x60;free&#x60; or &#x60;discount&#x60; reward counts once its purchase is complete. | [default to null] |
| **locked\_rewards** | [**List**](MilestoneReward.md) | Rewards on milestones the player has not reached. | [default to null] |
| **milestone\_reached\_at** | **Date** | When the player reached &#x60;current_milestone&#x60; this period. Null when &#x60;current_milestone&#x60; is null, and for a player with no purchases yet this period (even if they hold a 0-point milestone). | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

