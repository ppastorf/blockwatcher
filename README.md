# Blockchain Node Monitor

A lightweight, modular monitoring dashboard for blockchain nodes built with Go and vanilla
JavaScript.

## Dependencies

- Golang 1.21 or later
- Gnu Make
- Docker

## Configuration

#### Environment variables

---

| Name | Description           | Default |
| ---- | --------------------- | ------- |
| PORT | Server port to listen | 8080    |

#### Node Configuration

Nodes are configured with the following properties:

```json
{}
```

## Development

#### Code Formatting

This project uses [pre-commit](https://pre-commit.com/) hooks to ensure consistent code formatting
across all languages. Install it :

```bash
pip install pre-commit
```

Enable it in this repository:

```bash
pre-commit install
```

#### Docker

You can run the application with Docker with:

```bash
make build-docker
make run-docker
```

Or using the docker-compose file available in the `build` directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

MIT License - see LICENSE file for details.

## Support

For issues and questions:

- Create an issue in the repository
- Check the documentation
