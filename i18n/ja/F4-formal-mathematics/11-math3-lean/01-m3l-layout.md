---
title: math3-lean のレイアウト
---

リポジトリ `tamnd/math3-lean` は、`Math3` [@math3lean2026] という名前の 1 つの Lake パッケージです。この章では、書籍のこの版で固定されているコミット (タグ v0.2.8、Lean および Mathlib v4.36.0 を含む) を使用します。

## 図書館

Lake パッケージは、そのファイルをライブラリに分割します。ファイル `lakefile.toml` にそれらがリストされています。ここからが始まりです。A1 のライブラリと演習のライブラリです。

```toml
name = "Math3"
version = "0.2.0"
defaultTargets = ["Math3Core", "F1", "A1", "A2", "N1", "N2", "D1", "P1", "S1", "S11", "S23"]

[leanOptions]
autoImplicit = false
relaxedAutoImplicit = false

[[require]]
name = "mathlib"
git = "https://github.com/leanprover-community/mathlib4"
rev = "v4.36.0"

[[lean_lib]]
name = "A1"
roots = ["Math3.A1"]
globs = ["Math3.A1.*"]

[[lean_lib]]
name = "Exercises"
roots = ["Math3.Exercises"]
globs = ["Math3.Exercises.*"]
```

レイアウトはいくつかのルールに従います。

- Lean の各ボリュームは 1 つのライブラリであり、ボリュームのコードが名前として付いています。そのファイルは `Math3/<code>/` にあり、章ごとに 1 つのファイルが `Math3/A1/Ch06LinearMaps.lean` として保存されます。その宣言は、`Math3.A1.Orthogonal` として名前空間 `Math3.<code>` にあります。
- ライブラリ `Math3Core` には、2 つ以上のボリュームに必要なものが保持されますが、1 つのボリュームの数学的な内容は含まれません。ピンではセクション 11.2 の属性 `book` を保持します。 Core は Lean と Mathlib のみをインポートします。
- ライブラリ `Exercises` には、Leanの本の演習が保持されており、それぞれに `sorry` を保持するスタブが付いています。ライブラリ `Solutions` には、それぞれの証明が保存されています。これら 2 つをインポートするライブラリは他にありません。
- ライブラリ `Math3Test` はテストを保持し、3 つのプログラム (`bookexport`、`checkaxioms`、および `checkimports`) がセクション 11.3 のチェックを実行します。

オプション `autoImplicit = false` を使用すると、Lean はファイルで宣言されていない変数を拒否します。

## ボリュームのグラフ

ボリュームは、必要なボリュームのみをインポートできます。ファイル `volumes.json` には、これらがどれであるかが示されています。各ボリュームでは、シリーズのロードマップと同様に、フィールド `requires` でその前提条件に名前を付けます。

```json
{ "code": "A2", "title": "Advanced Linear Algebra", "level": "undergraduate", "year": 1, "requires": ["A1", "N1"] },
{ "code": "P1", "title": "Probability", "level": "undergraduate", "year": 1, "requires": ["N1", "D1"] },
```

P1 のファイルは、N1 と D1 が必要とする N1 と D1、および F1 のモジュールをインポートできます。 A1 のモジュールはインポートできない可能性があります。 @fig:m3l-libraries はピンにグラフを描画します。これはセクション 5.3 のファイルの代わりにボリュームのレベルでのインポート グラフです。

::: figure fig:m3l-libraries {fig=f4-m3l-libraries width=1.0}
ピンにある math3-lean のライブラリ。矢印は、ボリュームから、`volumes.json` で必要な各ボリュームに移動します。各ボリュームは Core をインポートし、Core は Lean と Mathlib のみをインポートします。演習ではボリュームがインポートされ、ソリューションでは演習がインポートされます。破線のボックスはこのボリュームです。`volumes.json` のエントリには F1 と A1 が必要ですが、ピンにはまだライブラリがありません。
:::

::: check chk:m3l-layout
1. N1 の第 3 章の定理のLean形式はどのファイルとどの名前空間に含まれると思いますか?
2. N2 のファイルは F1 のモジュールをインポートできますか? @fig:m3l-librariesを使用してください。
3. メイン ライブラリが `Exercises` をインポートしないのはなぜですか?
:::
