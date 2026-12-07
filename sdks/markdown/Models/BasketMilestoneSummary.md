# BasketMilestoneSummary
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **program\_id** | **Integer** |  | [default to null] |
| **point\_term** | **String** |  | [default to null] |
| **point\_balance** | **Integer** |  | [default to null] |
| **current\_milestone\_id** | **Integer** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. | [default to null] |
| **next\_milestone\_id** | **Integer** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. | [default to null] |
| **points\_to\_next\_milestone** | **Integer** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

