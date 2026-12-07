# MilestoneReward
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **Integer** |  | [default to null] |
| **milestone\_id** | **Integer** | The milestone this reward belongs to. | [default to null] |
| **package\_id** | **Integer** | The numeric ID of the rewarded package. | [default to null] |
| **type** | **String** | What reaching the milestone gives the player:  - &#x60;free&#x60;: the package is free, once per period. - &#x60;unlocked&#x60;: the package can only be bought once the milestone is reached. - &#x60;exclusive&#x60;: the package can only be bought once the milestone is reached, and only once per period. - &#x60;discount&#x60;: a partial discount of &#x60;discount_percentage&#x60;, once per period. Can&#39;t be set up in the control panel; only returned for older rewards. | [default to null] |
| **discount\_percentage** | **BigDecimal** | The discount on the package, as a percentage. 100 for &#x60;free&#x60;, the discount for &#x60;discount&#x60;, null for &#x60;unlocked&#x60; and &#x60;exclusive&#x60;. | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

