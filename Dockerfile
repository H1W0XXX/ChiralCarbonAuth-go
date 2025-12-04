FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY startAuth output.sdf output.index ./
COPY static ./static
EXPOSE 28416
CMD ["/app/startAuth"]
