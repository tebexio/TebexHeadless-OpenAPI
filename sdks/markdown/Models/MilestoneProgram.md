# MilestoneProgram
## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| **id** | **Integer** |  | [default to null] |
| **name** | **String** |  | [default to null] |
| **description** | **String** |  | [default to null] |
| **point\_term** | **String** | What the store calls its points, for display. | [default to null] |
| **base\_earning\_rate** | **BigDecimal** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. | [default to null] |
| **include\_free\_packages** | **Boolean** | Whether free packages earn points. Null only if the program has no configuration in effect yet. | [default to null] |
| **free\_package\_points** | **Integer** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. | [default to null] |
| **start\_time** | **Date** | When the program starts. Null means it has no start date. | [default to null] |
| **expire\_time** | **Date** | When the program ends. Null means it has no end date. | [default to null] |
| **status** | **String** | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. | [default to null] |
| **rolling\_period** | **String** | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. | [default to null] |
| **current\_period\_start** | **Date** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. | [default to null] |
| **next\_period\_start** | **Date** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. | [default to null] |
| **milestones** | [**List**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. | [default to null] |

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

