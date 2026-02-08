#!/bin/bash
#
#SBATCH --mail-user=stewaney@cs.uchicago.edu
#SBATCH --mail-type=ALL
#SBATCH --job-name=proj3_benchmark 
#SBATCH --output=./slurm/out/%j.%N.stdout
#SBATCH --error=./slurm/out/%j.%N.stderr
#SBATCH --chdir=/home/stewaney/project-3-shruti072003/proj3/benchmark
#SBATCH --partition=debug 
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=16
#SBATCH --mem-per-cpu=900
#SBATCH --exclusive
#SBATCH --time=60:00


module load golang/1.19
cd /home/stewaney/project-3-shruti072003/proj3/benchmark

python3 benchmark.py
