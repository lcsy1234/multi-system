"""Reference queries for the multi-path split proposal, not runtime code."""
import sqlite3
import unittest


class SplitPaths(unittest.TestCase):
    def setUp(self):
        self.db = sqlite3.connect(':memory:')
        self.addCleanup(self.db.close)
        self.db.execute('create table source(factory,line,post,sku,dept,job)')
        self.db.executemany('insert into source values(?,?,?,?,?,?)', [
            ('A','1','P','X','D1','J1'), ('A','1','P','X','D1','J1'),
            ('A','2','P','Y','D1','J2'), ('B','1','P','Z','D2','J1'),
        ])

    def paths(self, *branches):
        projections = []
        for branch in branches:
            fields = branch.split(',')
            valid = ' and '.join(f"trim({field}) <> ''" for field in fields)
            projections.append(f'(select distinct {branch} from source where {valid})')
        query = 'select * from ' + ' natural join '.join(projections)
        return set(self.db.execute(query))

    def test_shared_factory(self):
        self.assertEqual(self.paths('factory,line,post','factory,sku'), {
            ('A','1','P','X'), ('A','1','P','Y'), ('A','2','P','X'),
            ('A','2','P','Y'), ('B','1','P','Z')})

    def test_independent_chain(self):
        groups = self.paths('factory,line,post','dept,job')
        self.assertEqual(len(groups), 9)
        self.assertNotIn(('A','1','P','D2','J2'), groups)
        self.assertIn(('B','1','P','D1','J2'), groups)

    def test_deeper_prefix(self):
        self.assertEqual(self.paths('factory,line,post','factory,line,sku'),
                         self.paths('factory,line,post,sku'))

    def test_mixed_and_actual(self):
        candidates = self.paths('factory,line,post','factory,sku','dept,job')
        actual = self.paths('factory,line,post,sku,dept,job')
        self.assertEqual((len(candidates),len(actual),len(candidates-actual)), (15,3,12))
        counts = dict((row[:-1],row[-1]) for row in self.db.execute(
            'select *,count(*) from source group by factory,line,post,sku,dept,job'))
        self.assertEqual(counts[('A','1','P','X','D1','J1')], 2)

    def test_redundant_prefix(self):
        self.assertEqual(self.paths('factory,line,post','factory'), self.paths('factory,line,post'))

    def test_missing_branch(self):
        self.db.execute("update source set sku=null where factory='B'")
        self.db.execute("insert into source values('A',null,null,'W',null,null)")
        groups = self.paths('factory,line,post','factory,sku')
        self.assertEqual(len(groups), 6)
        self.assertTrue(all(row[0]=='A' for row in groups))
        self.assertIn(('A','2','P','W'), groups)

    def test_empty_source(self):
        self.db.execute('delete from source')
        self.assertFalse(self.paths('factory,line,post','dept,job'))


if __name__ == '__main__':
    unittest.main()
