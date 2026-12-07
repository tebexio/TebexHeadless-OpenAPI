

# MilestoneProgram

A store's Milestones (loyalty) program.

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Integer** |  |  |
|**name** | **String** |  |  |
|**description** | **String** |  |  |
|**pointTerm** | **String** | What the store calls its points, for display. |  |
|**baseEarningRate** | **BigDecimal** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. |  |
|**includeFreePackages** | **Boolean** | Whether free packages earn points. Null only if the program has no configuration in effect yet. |  |
|**freePackagePoints** | **Integer** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. |  |
|**startTime** | **OffsetDateTime** | When the program starts. Null means it has no start date. |  |
|**expireTime** | **OffsetDateTime** | When the program ends. Null means it has no end date. |  |
|**status** | [**StatusEnum**](#StatusEnum) | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. |  |
|**rollingPeriod** | [**RollingPeriodEnum**](#RollingPeriodEnum) | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. |  |
|**currentPeriodStart** | **OffsetDateTime** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. |  |
|**nextPeriodStart** | **OffsetDateTime** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. |  |
|**milestones** | [**List&lt;Milestone&gt;**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. |  |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| DRAFT | &quot;draft&quot; |
| ACTIVE | &quot;active&quot; |
| STOPPED | &quot;stopped&quot; |



## Enum: RollingPeriodEnum

| Name | Value |
|---- | -----|
| MONTHLY | &quot;monthly&quot; |
| ANNUALLY | &quot;annually&quot; |
| NULL | &quot;null&quot; |



