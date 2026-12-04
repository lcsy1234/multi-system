export function legacyParents(fields: string[], cascadeFields?: string[]) {
  const cascade = new Set(cascadeFields ?? fields.filter(key => /^(factory|line|position)_(name|code)$/.test(key)));
  let previous = '';
  return fields.map(key => {
    if (!cascade.has(key)) return '';
    const parent = previous;
    previous = key;
    return parent;
  });
}

export function fieldPaths(fields: string[], parents: string[]) {
  if (parents.length !== fields.length || new Set(fields).size !== fields.length) throw Error('拆表路径配置无效');
  const paths: number[][] = [];
  parents.forEach((parent, index) => {
    const ancestor = fields.indexOf(parent);
    if (parent && (ancestor < 0 || ancestor >= index)) throw Error('路径上级必须位于当前字段之前');
    paths.push(parent ? [...paths[ancestor], index] : [index]);
  });
  return paths;
}

export function cascadeGroups(fields: string[], parents: string[]) {
  const branches = new Set(parents);
  return fieldPaths(fields, parents).filter((_, index) => !branches.has(fields[index]))
    .map(path => path.map(index => fields[index]));
}

export function splitGroupConfig(groups: string[][]) {
  const parentByField = new Map<string, string>();
  for (const group of groups) {
    if (!group.length) return {error: '请为每个级联组绑定字段，或删除空组。'} as const;
    for (const [index, field] of group.entries()) {
      const parent = group[index - 1] ?? '';
      if (parentByField.has(field) && parentByField.get(field) !== parent)
        return {error: '跨组重复使用的字段必须具有相同的上级路径。'} as const;
      parentByField.set(field, parent);
    }
  }
  if (groups.some((group,index) => groups.some((other,otherIndex) => index !== otherIndex && group.every((key,pos) => key === other[pos]))))
    return {error: '两个级联组不能完全重复，也不能整组只是另一组的前缀。'} as const;
  return {fields: Array.from(parentByField.keys()), parents: Array.from(parentByField.values())};
}

export function splitCountFormula(keys: string[], parents: string[], actualOnly: boolean, label: (key:string) => string) {
  if (actualOnly) return `完整明细中（${keys.map(label).join('、')}）的去重组合数`;
  function factor(key: string, prefix: string[]): string {
    const path = [...prefix, label(key)];
    const children = keys.filter((_, index) => parents[index] === key);
    if (!children.length) return `去重数（${path.join(' → ')}）`;
    if (children.length === 1) return factor(children[0], path);
    return `按${path.join(' → ')}分别求和〔${children.map(child => factor(child, [])).join(' × ')}〕`;
  }
  return keys.filter((_, index) => !parents[index]).map(key => factor(key, [])).join(' × ');
}

export function pathChoices(paths: number[][]) {
  const choices = paths.map(() => new Map<string, Set<string>>());
  return {
    observe(values: string[]) {
      paths.forEach((path, index) => {
        const tuple = path.map(position => values[position]);
        if (!tuple.every(value => value.trim())) return;
        const parent = JSON.stringify(tuple.slice(0, -1));
        let options = choices[index].get(parent);
        if (!options) choices[index].set(parent, options = new Set());
        options.add(tuple[tuple.length - 1]);
      });
    },
    generate(emit: (values: string[]) => void, onFactors?: (counts: number[]) => void) {
      const cap = 12001;
      const counts = paths.map(() => new Map<string, number>());
      for (let index = paths.length - 1; index >= 0; index--) {
        const children = paths.flatMap((path, child) => path[path.length - 2] === index ? [child] : []);
        for (const [parent, options] of choices[index]) {
          let count = 0;
          const ancestors: string[] = JSON.parse(parent);
          for (const value of options) {
            const prefix = JSON.stringify([...ancestors, value]);
            const combinations = children.reduce((product, child) => Math.min(cap, product * (counts[child].get(prefix) ?? 0)), 1);
            if (!combinations) options.delete(value);
            count = Math.min(cap, count + combinations);
          }
          counts[index].set(parent, count);
        }
      }
      const factors = paths.flatMap((path,index) => path.length === 1 ? [counts[index].get('[]') ?? 0] : []);
      const total = factors.reduce((product, count) => Math.min(cap, product * count), 1);
      onFactors?.(factors);
      if (!total) return;
      if (total >= cap) throw Error('拆表组合超过单批上限 12000，请缩小数据范围或调整拆表项');
      const values: string[] = [];
      function visit(index: number) {
        if (index === paths.length) return emit([...values]);
        const prefix = paths[index].slice(0, -1).map(position => values[position]);
        for (const value of choices[index].get(JSON.stringify(prefix)) ?? []) {
          values[index] = value;
          visit(index + 1);
        }
      }
      visit(0);
    },
  };
}
