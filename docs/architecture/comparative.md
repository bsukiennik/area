# Architecture comparative study

## Monolithic architecture

A monolithic architecture implements all the required code for an application in one central location. It isn't tasked to translate communication from different services.

It usually contains three components:
- Client-side interface (frontend)
- Server-side application (backend)
- Database

In our case, we have a fourth component:
- Mobile application

This architecture has multiple advantages. It's centralisation makes developement and deployement easier, since everything is in the same place. It is also more secure, since it is a closed system.

It also comes with disadvantages. Everything in the same place could mean that the application is tightly coupled, making the introduction of new technologies harder. Moreover, a single simple change often leads to shutdown the entire application for a small update.

## Microservices architecture

A microservice architecture implements the required code in numerous, loosely coupled components.

Like monolithic architecture, it comes with advantages:
- The application is divided into independent services, making it easier to maintain and scale individual components according to their workload.
- Each microservice operates independently, reducing dependencies and limiting the impact of changes to other services.
- Services can be tested, updated, and deployed independently, simplifying automated testing and continuous integration.

and disadvantages:
- Difficult implementation, managing multiple services requires additional configuration, infrastructure, and communication mechanisms.
- More network communication means more potential entry points that need to be secured.
- Communication between services introduces network overhead, which can increase response times compared to a monolithic architecture.

## Comparative table

| Criteria | Monolithic architecture | Microservices architecture |
|---|---|---|
| **Structure** | The application is constructed as a single unit, with its components centralized in one application. | The application is divided into smaller, independently deployable services. |
| **Creation** | Easier to develop initially due to its simpler design and centralized structure. | More complex to plan and develop due to the need to manage multiple independent services. |
| **Complexity** | Suitable for smaller applications, but can become difficult to maintain as the application grows. | Better suited to increasingly complex applications, allowing new functionalities and services to be added independently. |
| **Scalability** | Scaling generally requires scaling the entire application, even if only one component needs additional resources. | Individual services can be scaled independently according to their workload. |
| **Maintainability** | Tightly coupled components mean that changes can affect other parts of the application. | Loosely coupled services limit the impact of changes on other components. |
| **Deployment** | The entire application is generally deployed together, meaning even small updates may require redeploying the whole application. | Services can be updated and deployed independently. |
| **Testing** | Testing may involve the entire application, making isolated testing more difficult. | Services can be tested independently, simplifying automated testing and continuous integration. |
| **Debugging** | Easier to debug due to the centralized structure and simpler execution flow. | More difficult to debug because operations can involve communication between multiple services. |
| **Security** | More centralized communication means fewer network entry points to secure. | More network communication introduces additional potential entry points and security risks. |
| **Performance** | Internal communication generally has less overhead, resulting in lower latency between components. | Communication between services introduces network overhead, which can increase response times. |
| **Flexibility** | Introducing new technologies or modifying components can be harder due to tighter coupling. | Services can be developed independently, allowing different technologies to be used where appropriate. |
| **Infrastructure** | Requires less infrastructure and is generally easier to deploy and manage. | Requires additional infrastructure to manage communication, deployment, monitoring, and service availability. |

Monolithic architecture is generally simpler to implement and deploy, making it suitable for projects with limited complexity. Microservices offer greater flexibility, scalability, and independence, but introduce additional complexity. For this project, a modular monolithic architecture could provide a good balance between the two.
