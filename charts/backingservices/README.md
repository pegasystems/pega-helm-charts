# BackingServices Helm chart

You deploy dedicated services to support Pega Infinity as an independent microservice using the Pega Infinity backing service Helm charts. To use these services, deploy the backing services chart independently following the instructions below.

The backingservices chart supports deployment of the following services. Each of these readme files provide a detailed description of possible configurations and their default values as applicable.

* [Search and Reporting Service](./charts/srs/README.md)
* [Constellation App Static Content](./charts/constellation/README.md)
* [Constellation Messaging](./charts/constellation-messaging/README.md)
* [Vector Store](./charts/vector-store/README.md)
* [Infinity Rules MCP](./charts/infinity-rules-mcp/README.md)