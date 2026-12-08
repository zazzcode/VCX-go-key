# Security policy

**Do not deploy VCX-go.**

VCX-go is a sample cryptocurrency exchange application designed to carry deliberate security weaknesses for testing and training. Every listener binds `127.0.0.1` only, all accounts and market data are fake, and nothing persists after shutdown.

**The answers are in `VCX-go-key`:** https://github.com/zazzcode/VCX-go-key.

This initial version holds the application's foundation only and carries no deliberate weakness in code yet; deliberate weaknesses follow in later updates. Do not open security advisories or vulnerability reports for deliberate flaws in this sample application.
