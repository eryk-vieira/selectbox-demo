tailwind-v4:
	@which tailwindcssv4 > /dev/null || (echo "tailwindcss is not installed. Installing..." && \
		curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-linux-x64 \
   		&& chmod +x tailwindcss-linux-x64 \
    	&& mv tailwindcss-linux-x64 /usr/local/bin/tailwindcssv4)

	tailwindcssv4 -i ./assets/css/input.css -o ./assets/css/output.css
	
	
