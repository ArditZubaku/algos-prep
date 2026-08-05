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
  const stack: Array<Node<T>> = [root];

  while (stack.length > 0) {
    const current = stack.pop();
    if (!current) continue;

    values.push(current.value);

    if (current.right) {
      stack.push(current.right);
    }

    if (current.left) {
      stack.push(current.left);
    }
  }

  return values;
}
