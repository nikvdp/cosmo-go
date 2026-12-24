#!/usr/bin/perl
use strict;
use warnings;
use POSIX qw(setsid WNOHANG);
use Time::HiRes qw(time sleep);
my $seconds = shift @ARGV;
die "usage: timeout.pl SECONDS COMMAND...\n" unless $seconds && @ARGV;
my $pid = fork();
die "fork: $!\n" unless defined $pid;
if (!$pid) {
    setsid() >= 0 or die "setsid: $!\n";
    exec '/bin/sh', '-c', '"$@"', 'cosmo-check', @ARGV;
    die "exec $ARGV[0]: $!\n";
}
my $stop = sub {
    kill 'TERM', -$pid;
    sleep 2;
    kill 'KILL', -$pid;
    waitpid($pid, 0);
};
$SIG{TERM} = $SIG{INT} = sub { $stop->(); exit 143; };
my $deadline = time() + $seconds;
my $peak = 0;
while (1) {
    my $waited = waitpid($pid, WNOHANG);
    if ($waited == $pid) {
        my $status = $?;
        kill 'TERM', -$pid;
        sleep 0.1;
        kill 'KILL', -$pid;
        print STDERR "HARNESS-PEAK-RSS-KIB=$peak\n";
        exit (($status & 127) ? 128 + ($status & 127) : $status >> 8);
    }
    die "waitpid: $!\n" if $waited < 0;
    if (time() >= $deadline) {
        print STDERR "HARNESS-WALL-TIMEOUT=$seconds\n";
        $stop->(); exit 124;
    }
    my $rss = 0;
    if (open my $ps, '-|', '/bin/ps', '-o', 'rss=', '-g', "$pid") {
        while (<$ps>) {
            $rss += $1 if /^\s*(\d+)\s*$/;
        }
        close $ps;
    }
    $peak = $rss if $rss > $peak;
    if ($rss > 1572864) {
        print STDERR "HARNESS-RSS-LIMIT-KIB=$rss\n";
        $stop->(); exit 125;
    }
    sleep 1;
}
