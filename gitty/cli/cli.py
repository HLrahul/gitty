import click
from .porcelain import (
    init_cmd,
    add_cmd,
    commit_cmd,
    branch_cmd,
    checkout_cmd,
    log_cmd,
    config_cmd,
)
from .plumbing import (
    hash_object_cmd,
    cat_file_cmd,
    write_tree_cmd,
    commit_tree_cmd,
    update_ref_cmd,
)


@click.group()
def cli():
    """Gitty is a toy version control system written in Python mimicking Git."""
    pass


cli.add_command(init_cmd, name="init")
cli.add_command(add_cmd, name="add")
cli.add_command(commit_cmd, name="commit")
cli.add_command(branch_cmd, name="branch")
cli.add_command(checkout_cmd, name="checkout")
cli.add_command(log_cmd, name="log")
cli.add_command(config_cmd, name="config")

cli.add_command(hash_object_cmd, name="hash-object")
cli.add_command(cat_file_cmd, name="cat-file")
cli.add_command(write_tree_cmd, name="write-tree")
cli.add_command(commit_tree_cmd, name="commit-tree")
cli.add_command(update_ref_cmd, name="update-ref")
