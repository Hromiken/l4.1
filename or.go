package or

func Or(channels ...<-chan any) <-chan any {

	if len(channels) == 0 {
		return nil
	}
	if len(channels) == 1 {
		return channels[0]
	}

	orDoneChannel := make(chan any)
	go func() {
		defer close(orDoneChannel)
		switch len(channels) {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-channels[2]:
			case <-Or(append(channels[3:], orDoneChannel)...):
			}

		}
	}()

	return orDoneChannel
}
