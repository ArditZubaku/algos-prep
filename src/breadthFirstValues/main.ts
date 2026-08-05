type Node<T extends any> = {
  value: T;
  left: Node<T>;
  right: Node<T>;
};

function main<T extends any>(root: Node<T>): Array<T> {
  if (!root) {
    return [];
  }

  const values: Array<T> = [];
  const queue: Array<Node<T>> = [root];

  while (queue.length > 0) {
    const current = queue.shift();
    if (!current) continue;

    values.push(current.value);

    if (current.left) {
      queue.push(current.left);
    }

    if (current.right) {
      queue.push(current.right);
    }
  }

  return values;
}
