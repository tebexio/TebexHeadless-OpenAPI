# # BasketMilestoneSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**program_id** | **int** |  |
**point_term** | **string** |  |
**point_balance** | **int** |  |
**current_milestone_id** | **int** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. |
**next_milestone_id** | **int** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. |
**points_to_next_milestone** | **int** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
