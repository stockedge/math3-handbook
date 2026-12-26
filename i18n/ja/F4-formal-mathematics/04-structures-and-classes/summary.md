---
title: 概要
---

- 構造体は 1 つのコンストラクターを持つ帰納型で、その引数は名前付きフィールド (@def:cls-structure) です。 Lean は各フィールドの投影を定義します。値はコンストラクター、山括弧、またはフィールド名を使用して書き込まれ、eta ルールは `rfl` によって保持されます。
- フィールドは証明を保持できるため、構造体の値はその証明を保持します。 `Rat` は分子、分母を保持し、分数が最小の項であることを証明します。 `extends` は親のフィールドをコピーし、2 つの親によって共有されるフィールドが 1 回表示されます。
- サブタイプ `{x : α // p x}` は、値と、`p` がそれに対して保持する証明 (@def:cls-subtype) を保持します。サブタイプはタイプであり、セット `{x | p x}` は述語です。
- バンドルされた概念は、線形マップ `V →ₗ[ℝ] W` (@def:cls-bundled) のように、データとその証明を 1 つの構造に保持します。 Mathlib は、それが構成するマップをバンドルし、`Continuous f` などのプロパティをバンドルされていない状態に保ちます。
- 型クラスは、Lean がそれ自体で値を見つける構造体です (@def:cls-type-class)。インスタンスはクラス (@def:cls-instance) の宣言された値です。角括弧内の引数は、インスタンス検索によって見つかります。 `+` や数字などの表記は、`HAdd`、`Add`、`OfNat` のクラスを経由します。
- インスタンス検索は、インスタンス引数を新しい目標としてインスタンスをチェーンし、目標が失敗すると元に戻ります (@def:cls-instance-search、@alg:cls-instance-search)。 `#synth` に結果が表示されます。 1 つのインスタンスへの 2 つのパスはひし形を形成し、Mathlib は 2 つの値を `rfl` によって等しくします。
- 代数階層は、`extends` (@def:cls-algebraic-hierarchy) によってリンクされたクラスのグラフです。 `Group.ofLeftAxioms` は 3 つの公理からグループを作成します (@prop:cls-group-from-monoid)。 `Module K V` と `Field K` および `AddCommGroup V` は、ベクトル空間 (@prop:cls-module-is-vector-space) の 8 つの公理を与えます。
- 強制法は、Lean が挿入して `↑` (@def:cls-coercion) として表示する関数です。キャスト `Nat.cast`、`Int.cast`、および `Rat.cast` は、`ℕ`、`ℤ`、`ℚ`、および `ℝ` をリンクします。これらは、`push_cast`、`norm_cast`、および `exact_mod_cast` が使用する加算 (@prop:cls-cast-add) およびその他の演算を尊重します。 `ℕ` の減算は考慮されません。
- 命題は、`Decidable p` のインスタンスがそれを反映するブール値 (@def:cls-decidable) を与えるときに決定可能です。 `if` と `decide` にはそのようなインスタンスが必要です。実数の等しいかどうかは古典論理によってのみ決定できるため、それをテストする定義は `noncomputable` でなければなりません。
